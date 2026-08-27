package service

import (
	"context"
	netmail "net/mail"
	"time"

	"go.uber.org/zap"
	"golang.org/x/oauth2"
	googleoauth "golang.org/x/oauth2/google"
	gmailapi "google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"

	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/config"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/utils"
)

const (
	me              = "me"
	maxHistoryPages = 50
)

type GmailService interface {
	AuthURL(state string) string
	Exchange(ctx context.Context, code string) (*oauth2.Token, error)
	Token(ctx context.Context, token *oauth2.Token) (*oauth2.Token, error)
	Profile(ctx context.Context, token *oauth2.Token) (*dto.MailProfile, error)
	ListIDs(ctx context.Context, token *oauth2.Token, search, pageToken string, pageSize int64) (*dto.MailPage, error)
	History(ctx context.Context, token *oauth2.Token, startHistoryID uint64) (*dto.MailPage, error)
	Get(ctx context.Context, token *oauth2.Token, gmailMessageID string) (*dto.MailMessage, error)
}

type gmailService struct {
	oauth *oauth2.Config
}

func NewGmailService(cfg *config.OAuthConfig) (GmailService, error) {
	if cfg.ClientID() == "" || cfg.ClientSecret() == "" || cfg.RedirectURL() == "" {
		logger.Error(context.Background(), "gmail oauth client id, secret and redirect url are required")
		return nil, errs.GoogleConnectFailed
	}
	return &gmailService{
		oauth: &oauth2.Config{
			ClientID:     cfg.ClientID(),
			ClientSecret: cfg.ClientSecret(),
			RedirectURL:  cfg.RedirectURL(),
			Scopes:       cfg.Scopes(),
			Endpoint:     googleoauth.Endpoint,
		},
	}, nil
}

func (s *gmailService) AuthURL(state string) string {
	return s.oauth.AuthCodeURL(state,
		oauth2.AccessTypeOffline,
		oauth2.ApprovalForce,
		oauth2.SetAuthURLParam("include_granted_scopes", "true"),
	)
}

func (s *gmailService) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	token, err := s.oauth.Exchange(ctx, code)
	if err != nil {
		logger.Error(ctx, "gmail token exchange failed", zap.Error(err))
		return nil, errs.GoogleConnectFailed.Wrap(err)
	}
	if token.RefreshToken == "" {
		logger.Warn(ctx, "gmail token exchange returned no refresh token")
	}
	return token, nil
}

func (s *gmailService) Token(ctx context.Context, token *oauth2.Token) (*oauth2.Token, error) {
	fresh, err := s.oauth.TokenSource(ctx, token).Token()
	if err != nil {
		logger.Error(ctx, "gmail token refresh failed", zap.Error(err))
		return nil, errs.TokenExpired.Wrap(err)
	}
	return fresh, nil
}

func (s *gmailService) Profile(ctx context.Context, token *oauth2.Token) (*dto.MailProfile, error) {
	svc, err := s.api(ctx, token)
	if err != nil {
		return nil, err
	}

	profile, err := svc.Users.GetProfile(me).Context(ctx).Do()
	if err != nil {
		logger.Error(ctx, "gmail get profile failed", zap.Error(err))
		return nil, errs.GmailFetchFailed.Wrap(err)
	}

	return &dto.MailProfile{Email: profile.EmailAddress, HistoryID: profile.HistoryId}, nil
}

func (s *gmailService) ListIDs(
	ctx context.Context,
	token *oauth2.Token,
	search, pageToken string,
	pageSize int64,
) (*dto.MailPage, error) {
	svc, err := s.api(ctx, token)
	if err != nil {
		return nil, err
	}

	call := svc.Users.Messages.List(me).Q(search).MaxResults(pageSize).Context(ctx)
	if pageToken != "" {
		call = call.PageToken(pageToken)
	}

	response, err := call.Do()
	if err != nil {
		logger.Error(ctx, "gmail list messages failed", zap.String("search", search), zap.Error(err))
		return nil, errs.GmailFetchFailed.Wrap(err)
	}

	page := &dto.MailPage{MessageIDs: make([]string, 0, len(response.Messages)), NextPageToken: response.NextPageToken}
	for _, message := range response.Messages {
		page.MessageIDs = append(page.MessageIDs, message.Id)
	}
	if len(page.MessageIDs) == 0 {
		logger.Warn(ctx, "gmail list returned no messages", zap.String("search", search))
	}
	return page, nil
}

func (s *gmailService) History(ctx context.Context, token *oauth2.Token, startHistoryID uint64) (*dto.MailPage, error) {
	svc, err := s.api(ctx, token)
	if err != nil {
		return nil, err
	}

	page := &dto.MailPage{}
	seen := make(map[string]bool)
	pageToken := ""

	for fetched := 0; fetched < maxHistoryPages; fetched++ {
		call := svc.Users.History.List(me).
			StartHistoryId(startHistoryID).
			HistoryTypes("messageAdded").
			LabelId("INBOX").
			Context(ctx)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		response, err := call.Do()
		if err != nil {
			logger.Error(ctx, "gmail history list failed",
				zap.Uint64("start_history_id", startHistoryID),
				zap.Error(err),
			)
			return nil, errs.GmailFetchFailed.Wrap(err)
		}

		if response.HistoryId > 0 {
			page.HistoryID = response.HistoryId
		}
		for _, record := range response.History {
			for _, added := range record.MessagesAdded {
				if added.Message == nil || seen[added.Message.Id] {
					continue
				}
				seen[added.Message.Id] = true
				page.MessageIDs = append(page.MessageIDs, added.Message.Id)
			}
		}

		pageToken = response.NextPageToken
		if pageToken == "" {
			break
		}
	}

	if pageToken != "" {
		logger.Warn(ctx, "gmail history hit the page ceiling, falling back to a windowed search",
			zap.Uint64("start_history_id", startHistoryID),
			zap.Int("max_pages", maxHistoryPages),
		)
		return nil, errs.GmailFetchFailed
	}

	if len(page.MessageIDs) == 0 {
		logger.Warn(ctx, "gmail history returned no new messages",
			zap.Uint64("start_history_id", startHistoryID),
		)
	}
	return page, nil
}

func (s *gmailService) Get(ctx context.Context, token *oauth2.Token, gmailMessageID string) (*dto.MailMessage, error) {
	svc, err := s.api(ctx, token)
	if err != nil {
		return nil, err
	}

	message, err := svc.Users.Messages.Get(me, gmailMessageID).Format("full").Context(ctx).Do()
	if err != nil {
		logger.Error(ctx, "gmail get message failed",
			zap.String("gmail_message_id", gmailMessageID),
			zap.Error(err),
		)
		return nil, errs.GmailFetchFailed.Wrap(err)
	}

	var headers []*gmailapi.MessagePartHeader
	if message.Payload != nil {
		headers = message.Payload.Headers
	}

	from := utils.MessageHeader(headers, "From")
	if parsed, parseErr := netmail.ParseAddress(from); parseErr == nil {
		from = parsed.Address
	} else {
		logger.Warn(ctx, "could not parse From header, keeping raw value",
			zap.String("gmail_message_id", gmailMessageID),
			zap.String("from", from),
		)
	}

	return &dto.MailMessage{
		GmailMessageID: message.Id,
		ThreadID:       message.ThreadId,
		From:           from,
		Subject:        utils.MessageHeader(headers, "Subject"),
		Snippet:        message.Snippet,
		Body:           utils.MessageBody(ctx, message.Payload),
		InternalDate:   time.UnixMilli(message.InternalDate).UTC(),
	}, nil
}

func (s *gmailService) api(ctx context.Context, token *oauth2.Token) (*gmailapi.Service, error) {
	svc, err := gmailapi.NewService(ctx, option.WithTokenSource(s.oauth.TokenSource(ctx, token)))
	if err != nil {
		logger.Error(ctx, "create gmail api client failed", zap.Error(err))
		return nil, errs.GmailFetchFailed.Wrap(err)
	}
	return svc, nil
}

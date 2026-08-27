package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/services/finance/internal/config"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/db"
	"nimbus.ai/services/finance/internal/model/enum"
	prepository "nimbus.ai/services/finance/internal/repository/postgres"
	rrepository "nimbus.ai/services/finance/internal/repository/redis"
	"nimbus.ai/services/finance/internal/utils"
)

type AccountService interface {
	ConnectURL(ctx context.Context, userID uuid.UUID) (string, error)
	Complete(ctx context.Context, state, code string) error
	Disconnect(ctx context.Context, userID uuid.UUID) error
	Get(ctx context.Context, userID uuid.UUID) (*db.MailAccount, error)
	Refresh(ctx context.Context, account *db.MailAccount) (*db.MailAccount, error)
}

type accountService struct {
	gmail      GmailService
	state      rrepository.StateRepository
	accounts   prepository.MailAccountRepository
	senders    prepository.MailSenderRepository
	categories prepository.CategoryRepository
	tx         *orm.TxManager
}

func NewAccountService(
	gmail GmailService,
	state rrepository.StateRepository,
	accounts prepository.MailAccountRepository,
	senders prepository.MailSenderRepository,
	categories prepository.CategoryRepository,
	tx *orm.TxManager,
) AccountService {
	return &accountService{
		gmail:      gmail,
		state:      state,
		accounts:   accounts,
		senders:    senders,
		categories: categories,
		tx:         tx,
	}
}

func (s *accountService) ConnectURL(ctx context.Context, userID uuid.UUID) (string, error) {
	state := uuid.NewString()
	if err := s.state.Save(ctx, state, userID); err != nil {
		return "", err
	}
	return s.gmail.AuthURL(state), nil
}

func (s *accountService) Complete(ctx context.Context, state, code string) error {
	if state == "" || code == "" {
		logger.Warn(ctx, "gmail callback missing state or code")
		return errs.GoogleStateInvalid
	}

	userID, err := s.state.Consume(ctx, state)
	if err != nil {
		return err
	}

	token, err := s.gmail.Exchange(ctx, code)
	if err != nil {
		return err
	}

	profile, err := s.gmail.Profile(ctx, token)
	if err != nil {
		return err
	}

	expiry := token.Expiry.UTC()
	account := &db.MailAccount{
		UserID:       userID,
		Provider:     "gmail",
		Email:        profile.Email,
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenExpiry:  &expiry,
		HistoryID:    profile.HistoryID,
		Status:       enum.AccountConnected,
	}

	return s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.accounts.Upsert(ctx, account); err != nil {
			return err
		}

		stored, err := s.accounts.GetByUser(ctx, userID)
		if err != nil {
			return err
		}

		if stored.HistoryID == 0 && profile.HistoryID > 0 {
			stored.HistoryID = profile.HistoryID
			if err := s.accounts.Update(ctx, stored, "history_id"); err != nil {
				return err
			}
		}

		if err := s.seedCategories(ctx, userID); err != nil {
			return err
		}

		senders, err := s.senders.ListByUser(ctx, userID)
		if err != nil {
			return err
		}
		if len(senders) > 0 {
			return nil
		}

		logger.Info(ctx, "seeding default sender rule",
			zap.String("user_id", userID.String()),
			zap.String("address", config.SeedSenderAddress),
		)
		return s.senders.Create(ctx, &db.MailSender{
			UserID:    userID,
			AccountID: stored.ID,
			Address:   config.SeedSenderAddress,
			Label:     config.SeedSenderLabel,
			ParserKey: config.SeedSenderParserKey,
			Enabled:   true,
		})
	})
}

func (s *accountService) seedCategories(ctx context.Context, userID uuid.UUID) error {
	total, err := s.categories.CountCategories(ctx, userID)
	if err != nil {
		return err
	}
	if total > 0 {
		logger.Warn(ctx, "categories already exist, not seeding again",
			zap.String("user_id", userID.String()),
			zap.Int64("existing", total),
		)
		return nil
	}

	logger.Info(ctx, "seeding categories and rules", zap.String("user_id", userID.String()))
	if err := s.categories.SeedCategories(ctx, utils.SeedCategories(userID)); err != nil {
		return err
	}
	return s.categories.SeedRules(ctx, utils.SeedRules(userID))
}

func (s *accountService) Disconnect(ctx context.Context, userID uuid.UUID) error {
	account, err := s.accounts.GetByUser(ctx, userID)
	if err != nil {
		return err
	}

	account.AccessToken = ""
	account.RefreshToken = ""
	account.TokenExpiry = nil
	account.Status = enum.AccountDisconnected

	if err := s.accounts.Update(ctx, account, "access_token", "refresh_token", "token_expiry", "status"); err != nil {
		return err
	}

	logger.Info(ctx, "mailbox disconnected", zap.String("user_id", userID.String()))
	return nil
}

func (s *accountService) Get(ctx context.Context, userID uuid.UUID) (*db.MailAccount, error) {
	return s.accounts.GetByUser(ctx, userID)
}

func (s *accountService) Refresh(ctx context.Context, account *db.MailAccount) (*db.MailAccount, error) {
	if account.Status != enum.AccountConnected {
		logger.Warn(ctx, "mailbox is not connected",
			zap.String("account_id", account.ID.String()),
			zap.String("status", string(account.Status)),
		)
		return nil, errs.AccountDisconnected
	}
	if account.RefreshToken == "" {
		logger.Warn(ctx, "mailbox has no refresh token", zap.String("account_id", account.ID.String()))
		return nil, errs.TokenExpired
	}

	if account.TokenExpiry != nil && time.Now().UTC().Before(account.TokenExpiry.Add(-time.Minute)) {
		return account, nil
	}

	token, err := s.gmail.Token(ctx, utils.Token(account))
	if err != nil {
		account.Status = enum.AccountExpired
		if updateErr := s.accounts.Update(ctx, account, "status"); updateErr != nil {
			logger.Error(ctx, "marking account expired failed",
				zap.String("account_id", account.ID.String()),
				zap.Error(updateErr),
			)
			return nil, httperr.From(updateErr)
		}
		return nil, err
	}

	if utils.ApplyToken(account, token) {
		if err := s.accounts.Update(ctx, account, "access_token", "refresh_token", "token_expiry"); err != nil {
			return nil, err
		}
	}
	return account, nil
}

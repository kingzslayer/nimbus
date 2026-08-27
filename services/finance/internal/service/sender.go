package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/db"
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/parser"
	prepository "nimbus.ai/services/finance/internal/repository/postgres"
	"nimbus.ai/services/finance/internal/utils"
)

type SenderService interface {
	Parsers(ctx context.Context) []string
	List(ctx context.Context, userID uuid.UUID) ([]db.MailSender, error)
	Create(ctx context.Context, userID uuid.UUID, in dto.CreateSenderRequest) (*db.MailSender, error)
	Update(ctx context.Context, userID, id uuid.UUID, in dto.UpdateSenderRequest) (*db.MailSender, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

type senderService struct {
	accounts prepository.MailAccountRepository
	senders  prepository.MailSenderRepository
	registry *parser.Registry
}

func NewSenderService(
	accounts prepository.MailAccountRepository,
	senders prepository.MailSenderRepository,
	registry *parser.Registry,
) SenderService {
	return &senderService{accounts: accounts, senders: senders, registry: registry}
}

func (s *senderService) Parsers(ctx context.Context) []string {
	keys := s.registry.Keys()
	if len(keys) == 0 {
		logger.Warn(ctx, "no parsers are registered, sender rules cannot be created")
	}
	return keys
}

func (s *senderService) parserKey(ctx context.Context, raw string) (string, error) {
	key := strings.ToLower(strings.TrimSpace(raw))
	for _, known := range s.registry.Keys() {
		if key == known {
			return key, nil
		}
	}

	logger.Warn(ctx, "sender rule names a parser that is not registered",
		zap.String("parser_key", raw),
		zap.Strings("known", s.registry.Keys()),
	)
	return "", errs.ParserKeyUnknown
}

func (s *senderService) List(ctx context.Context, userID uuid.UUID) ([]db.MailSender, error) {
	return s.senders.ListByUser(ctx, userID)
}

func (s *senderService) Create(
	ctx context.Context,
	userID uuid.UUID,
	in dto.CreateSenderRequest,
) (*db.MailSender, error) {
	account, err := s.accounts.GetByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	key, err := s.parserKey(ctx, in.ParserKey)
	if err != nil {
		return nil, err
	}

	address, err := utils.SenderAddress(ctx, in.Address)
	if err != nil {
		return nil, err
	}

	sender := &db.MailSender{
		UserID:    userID,
		AccountID: account.ID,
		Address:   address,
		Label:     in.Label,
		ParserKey: key,
		Enabled:   true,
	}
	if err := s.senders.Create(ctx, sender); err != nil {
		return nil, err
	}

	logger.Info(ctx, "sender rule added",
		zap.String("user_id", userID.String()),
		zap.String("address", sender.Address),
	)
	return sender, nil
}

func (s *senderService) Update(
	ctx context.Context,
	userID, id uuid.UUID,
	in dto.UpdateSenderRequest,
) (*db.MailSender, error) {
	sender, err := s.senders.GetByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	fields := make([]string, 0, 3)
	if in.Label != nil {
		sender.Label = *in.Label
		fields = append(fields, "label")
	}
	if in.ParserKey != nil {
		key, err := s.parserKey(ctx, *in.ParserKey)
		if err != nil {
			return nil, err
		}
		sender.ParserKey = key
		fields = append(fields, "parser_key")
	}
	if in.Enabled != nil {
		sender.Enabled = *in.Enabled
		fields = append(fields, "enabled")
	}

	if len(fields) == 0 {
		logger.Warn(ctx, "sender update carried no changes", zap.String("sender_id", id.String()))
		return sender, nil
	}

	if err := s.senders.Update(ctx, sender, fields...); err != nil {
		return nil, err
	}
	return sender, nil
}

func (s *senderService) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.senders.Delete(ctx, userID, id)
}

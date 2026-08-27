package service

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/services/finance/internal/config"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/db"
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/model/enum"
	"nimbus.ai/services/finance/internal/parser"
	prepository "nimbus.ai/services/finance/internal/repository/postgres"
	"nimbus.ai/services/finance/internal/utils"
)

type Counts struct {
	Seen         int
	Stored       int
	Failed       int
	Transactions int
	Unmatched    int
}

type IngestService interface {
	Page(ctx context.Context, account *db.MailAccount, senders []db.MailSender, gmailIDs []string) (Counts, error)
	Replay(ctx context.Context, userID uuid.UUID, senders []db.MailSender) (int, error)
}

type ingestService struct {
	cfg        *config.SyncConfig
	gmail      GmailService
	messages   prepository.MailMessageRepository
	txns       prepository.TransactionRepository
	categories prepository.CategoryRepository
	dedupes    DedupeService
	registry   *parser.Registry
	tx         *orm.TxManager
}

func NewIngestService(
	cfg *config.SyncConfig,
	gmail GmailService,
	messages prepository.MailMessageRepository,
	txns prepository.TransactionRepository,
	categories prepository.CategoryRepository,
	dedupes DedupeService,
	registry *parser.Registry,
	tx *orm.TxManager,
) IngestService {
	return &ingestService{
		cfg:        cfg,
		gmail:      gmail,
		messages:   messages,
		txns:       txns,
		categories: categories,
		dedupes:    dedupes,
		registry:   registry,
		tx:         tx,
	}
}

func (s *ingestService) Page(
	ctx context.Context,
	account *db.MailAccount,
	senders []db.MailSender,
	gmailIDs []string,
) (Counts, error) {
	counts := Counts{Seen: len(gmailIDs)}
	if len(gmailIDs) == 0 {
		logger.Warn(ctx, "sync page carried no message ids", zap.String("account_id", account.ID.String()))
		return counts, nil
	}

	existing, err := s.messages.ExistingGmailIDs(ctx, account.ID, gmailIDs)
	if err != nil {
		return counts, err
	}

	rules, err := s.categories.ListEnabledRules(ctx, account.UserID)
	if err != nil {
		return counts, err
	}

	token := utils.Token(account)

	limiter := time.NewTicker(s.cfg.FetchInterval())
	defer limiter.Stop()

	group, gctx := errgroup.WithContext(ctx)
	group.SetLimit(s.cfg.FetchConcurrency())

	var stored, failed, created, unmatched atomic.Int64

	for _, gmailID := range gmailIDs {
		if existing[gmailID] {
			continue
		}

		cancelled := false
		select {
		case <-gctx.Done():
			cancelled = true
		case <-limiter.C:
		}
		if cancelled {
			logger.Warn(ctx, "sync page stopped before every message was fetched",
				zap.String("account_id", account.ID.String()),
				zap.Error(gctx.Err()),
			)
			break
		}

		group.Go(func() error {
			message, err := s.gmail.Get(gctx, token, gmailID)
			if err != nil {
				logger.Error(gctx, "fetching message failed, skipping it",
					zap.String("gmail_message_id", gmailID),
					zap.Error(err),
				)
				failed.Add(1)
				return nil
			}

			outcome, err := s.store(gctx, account, senders, rules, message)
			if err != nil {
				logger.Error(gctx, "storing message failed",
					zap.String("gmail_message_id", gmailID),
					zap.Error(err),
				)
				failed.Add(1)
				return nil
			}

			stored.Add(1)
			switch outcome {
			case enum.ParseParsed:
				created.Add(1)
			case enum.ParseUnmatched:
				unmatched.Add(1)
			}
			return nil
		})
	}

	if err := group.Wait(); err != nil {
		logger.Error(ctx, "sync page failed", zap.String("account_id", account.ID.String()), zap.Error(err))
		return counts, err
	}

	counts.Stored = int(stored.Load())
	counts.Failed = int(failed.Load())
	counts.Transactions = int(created.Load())
	counts.Unmatched = int(unmatched.Load())

	logger.Info(ctx, "sync page processed",
		zap.String("account_id", account.ID.String()),
		zap.Int("seen", counts.Seen),
		zap.Int("stored", counts.Stored),
		zap.Int("failed", counts.Failed),
		zap.Int("transactions", counts.Transactions),
		zap.Int("unmatched", counts.Unmatched),
	)
	return counts, nil
}

func (s *ingestService) Replay(ctx context.Context, userID uuid.UUID, senders []db.MailSender) (int, error) {
	batch := s.cfg.ReplayBatch()

	rules, err := s.categories.ListEnabledRules(ctx, userID)
	if err != nil {
		return 0, err
	}

	recovered, candidates, offset := 0, 0, 0
	for {
		if err := ctx.Err(); err != nil {
			logger.Warn(ctx, "replay stopped early",
				zap.String("user_id", userID.String()),
				zap.Error(err),
			)
			break
		}

		messages, _, err := s.messages.ListByStatus(ctx, userID, enum.ParseUnmatched, offset, batch)
		if err != nil {
			return recovered, err
		}
		if len(messages) == 0 {
			break
		}

		batchResolved := 0
		for i := range messages {
			resolved, created := s.reparse(ctx, &messages[i], senders, rules)
			if resolved {
				batchResolved++
			}
			if created {
				recovered++
			}
		}

		candidates += len(messages)
		offset += len(messages) - batchResolved

		if len(messages) < batch {
			break
		}
	}

	if candidates == 0 {
		logger.Warn(ctx, "replay found no unmatched messages", zap.String("user_id", userID.String()))
		return 0, nil
	}

	logger.Info(ctx, "replay finished",
		zap.String("user_id", userID.String()),
		zap.Int("candidates", candidates),
		zap.Int("recovered", recovered),
	)
	return recovered, nil
}

func (s *ingestService) reparse(
	ctx context.Context,
	record *db.MailMessage,
	senders []db.MailSender,
	rules []db.CategoryRule,
) (bool, bool) {
	result, parseErr := s.registry.Parse(ctx, utils.ParserFor(senders, record.FromAddress), parser.Message{
		GmailMessageID: record.GmailMessageID,
		Subject:        record.Subject,
		From:           record.FromAddress,
		Body:           record.RawBody,
		InternalDate:   record.InternalDate,
	})
	if errors.Is(parseErr, errs.ParserIgnored) {
		record.ParseStatus = enum.ParseIgnored
		record.RawBody = ""
		if err := s.messages.Update(ctx, record, "parse_status", "raw_body"); err != nil {
			logger.Error(ctx, "replay could not mark message ignored",
				zap.String("message_id", record.ID.String()),
				zap.Error(err),
			)
			return false, false
		}
		return true, false
	}

	if parseErr != nil {
		return false, false
	}

	err := s.tx.Do(ctx, func(ctx context.Context) error {
		txn := transactionFrom(record.UserID, record.ID, result)
		s.file(ctx, txn, rules)
		if err := s.txns.UpsertByMessage(ctx, txn); err != nil {
			return err
		}
		if err := s.dedupes.Inspect(ctx, txn); err != nil {
			return err
		}
		return s.markParsed(ctx, record)
	})
	if err != nil {
		logger.Error(ctx, "replay could not store transaction",
			zap.String("message_id", record.ID.String()),
			zap.Error(err),
		)
		return false, false
	}
	return true, true
}

func (s *ingestService) store(
	ctx context.Context,
	account *db.MailAccount,
	senders []db.MailSender,
	rules []db.CategoryRule,
	message *dto.MailMessage,
) (enum.ParseStatus, error) {
	from := strings.ToLower(message.From)
	parserKey := utils.ParserFor(senders, from)

	record := &db.MailMessage{
		UserID:         account.UserID,
		AccountID:      account.ID,
		GmailMessageID: message.GmailMessageID,
		ThreadID:       message.ThreadID,
		FromAddress:    from,
		Subject:        message.Subject,
		Snippet:        message.Snippet,
		InternalDate:   message.InternalDate,
		RawBody:        message.Body,
		ParserKey:      parserKey,
		ParseStatus:    enum.ParsePending,
	}

	outcome := enum.ParsePending
	err := s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.messages.Create(ctx, record); err != nil {
			return err
		}

		result, parseErr := s.registry.Parse(ctx, parserKey, parser.Message{
			GmailMessageID: message.GmailMessageID,
			Subject:        message.Subject,
			From:           message.From,
			Body:           message.Body,
			InternalDate:   message.InternalDate,
		})

		switch {
		case parseErr == nil:
			outcome = enum.ParseParsed
			txn := transactionFrom(account.UserID, record.ID, result)
			s.file(ctx, txn, rules)
			if err := s.txns.UpsertByMessage(ctx, txn); err != nil {
				return err
			}
			if err := s.dedupes.Inspect(ctx, txn); err != nil {
				return err
			}
			return s.markParsed(ctx, record)

		case errors.Is(parseErr, errs.ParserIgnored):
			outcome = enum.ParseIgnored
			record.ParseStatus = enum.ParseIgnored
			record.RawBody = ""
			return s.messages.Update(ctx, record, "parse_status", "raw_body")

		case errors.Is(parseErr, errs.ParserNoMatch):
			outcome = enum.ParseUnmatched
			record.ParseStatus = enum.ParseUnmatched
			return s.messages.Update(ctx, record, "parse_status")

		default:
			outcome = enum.ParseFailed
			record.ParseStatus = enum.ParseFailed
			record.ParseError = parseErr.Error()
			return s.messages.Update(ctx, record, "parse_status", "parse_error")
		}
	})

	return outcome, err
}

func (s *ingestService) markParsed(ctx context.Context, record *db.MailMessage) error {
	parsedAt := time.Now().UTC()
	record.ParseStatus = enum.ParseParsed
	record.ParsedAt = &parsedAt
	record.RawBody = ""
	return s.messages.Update(ctx, record, "parse_status", "parsed_at", "raw_body")
}

func (s *ingestService) file(ctx context.Context, txn *db.Transaction, rules []db.CategoryRule) {
	category := utils.MatchRule(ctx, rules, txn.Counterparty, txn.CounterVPA)
	if category == "" {
		logger.Warn(ctx, "no rule filed this transaction, it lands uncategorised",
			zap.String("counterparty", txn.Counterparty),
			zap.String("counter_vpa", txn.CounterVPA),
		)
		return
	}

	txn.Category = category
	txn.CategorySource = enum.CategoryAuto
}

func transactionFrom(userID, messageID uuid.UUID, result *parser.Result) *db.Transaction {
	return &db.Transaction{
		UserID:       userID,
		MessageID:    messageID,
		Direction:    result.Direction,
		AmountMinor:  result.AmountMinor,
		Currency:     result.Currency,
		OccurredAt:   result.OccurredAt,
		Counterparty: result.Counterparty,
		CounterVPA:   result.CounterVPA,
		AccountHint:  result.AccountHint,
		Method:       result.Method,
		ReferenceNo:  result.ReferenceNo,
		NeedsReview:  result.NeedsReview,
		Fingerprint: utils.Fingerprint(
			string(result.Direction),
			result.AmountMinor,
			result.Counterparty,
			result.CounterVPA,
		),
		CategorySource: enum.CategoryNone,
		DedupeStatus:   enum.DedupeUnique,
	}
}

package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/config"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/db"
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/model/enum"
	prepository "nimbus.ai/services/finance/internal/repository/postgres"
)

type DedupeService interface {
	Inspect(ctx context.Context, txn *db.Transaction) error
	Open(ctx context.Context, userID uuid.UUID, offset, limit int) ([]db.Transaction, int, error)
	Mark(ctx context.Context, userID, id uuid.UUID, in dto.MarkDuplicateRequest) (*db.Transaction, error)
	Impact(ctx context.Context, userID uuid.UUID, from, to time.Time) (dto.Summary, error)
}

type dedupeService struct {
	cfg  *config.RulesConfig
	txns prepository.TransactionRepository
}

func NewDedupeService(cfg *config.RulesConfig, txns prepository.TransactionRepository) DedupeService {
	return &dedupeService{cfg: cfg, txns: txns}
}

func (s *dedupeService) Inspect(ctx context.Context, txn *db.Transaction) error {
	twin, hard, err := s.txns.FindTwin(ctx, txn, s.cfg.DedupeWindow())
	if err != nil {
		return err
	}
	if twin == nil {
		return nil
	}

	keep, drop := twin, txn
	if drop.OccurredAt.Before(keep.OccurredAt) {
		keep, drop = txn, twin
	}

	drop.DuplicateOf = &keep.ID
	if hard {
		drop.DedupeStatus = enum.DedupeConfirmed
		logger.Info(ctx, "duplicate confirmed on a matching reference number",
			zap.String("transaction_id", drop.ID.String()),
			zap.String("duplicate_of", keep.ID.String()),
			zap.String("reference_no", drop.ReferenceNo),
		)
	} else {
		drop.DedupeStatus = enum.DedupeOpen
		logger.Warn(ctx, "possible duplicate found, leaving it for review",
			zap.String("transaction_id", drop.ID.String()),
			zap.String("duplicate_of", keep.ID.String()),
			zap.String("fingerprint", drop.Fingerprint),
		)
	}

	return s.txns.Update(ctx, drop, "duplicate_of", "dedupe_status")
}

func (s *dedupeService) Open(
	ctx context.Context,
	userID uuid.UUID,
	offset, limit int,
) ([]db.Transaction, int, error) {
	return s.txns.ListOpenDuplicates(ctx, userID, offset, limit)
}

func (s *dedupeService) Mark(
	ctx context.Context,
	userID, id uuid.UUID,
	in dto.MarkDuplicateRequest,
) (*db.Transaction, error) {
	txn, err := s.txns.GetByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if !in.Duplicate {
		if txn.DedupeStatus == enum.DedupeUnique {
			logger.Warn(ctx, "transaction was never flagged, nothing to clear",
				zap.String("transaction_id", id.String()),
			)
			return txn, nil
		}

		txn.DuplicateOf = nil
		txn.DedupeStatus = enum.DedupeDismissed
		if err := s.txns.Update(ctx, txn, "duplicate_of", "dedupe_status"); err != nil {
			return nil, err
		}

		logger.Info(ctx, "duplicate dismissed, it counts again", zap.String("transaction_id", id.String()))
		return txn, nil
	}

	if in.DuplicateOf == "" {
		logger.Warn(ctx, "duplicate mark carried no twin, confirming the existing link",
			zap.String("transaction_id", id.String()),
		)
		if txn.DuplicateOf == nil {
			return nil, errs.DuplicateNotFound
		}
	} else {
		twinID, err := uuid.Parse(in.DuplicateOf)
		if err != nil {
			logger.Warn(ctx, "duplicate mark carried an unreadable twin id",
				zap.String("transaction_id", id.String()),
				zap.String("duplicate_of", in.DuplicateOf),
				zap.Error(err),
			)
			return nil, errs.DuplicateNotFound.Wrap(err)
		}
		if twinID == id {
			logger.Warn(ctx, "transaction was marked a duplicate of itself",
				zap.String("transaction_id", id.String()),
			)
			return nil, errs.TransactionSelfDupe
		}
		if _, err := s.txns.GetByID(ctx, userID, twinID); err != nil {
			return nil, err
		}
		txn.DuplicateOf = &twinID
	}

	txn.DedupeStatus = enum.DedupeConfirmed
	if err := s.txns.Update(ctx, txn, "duplicate_of", "dedupe_status"); err != nil {
		return nil, err
	}

	logger.Info(ctx, "duplicate confirmed by hand, it is out of every total",
		zap.String("transaction_id", id.String()),
	)
	return txn, nil
}

func (s *dedupeService) Impact(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
) (dto.Summary, error) {
	return s.txns.DuplicateImpact(ctx, userID, from, to)
}

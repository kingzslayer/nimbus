package service

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/model/db"
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/model/enum"
	prepository "nimbus.ai/services/finance/internal/repository/postgres"
)

type TransactionService interface {
	List(ctx context.Context, userID uuid.UUID, filter dto.TransactionFilter, offset, limit int) ([]db.Transaction, int, error)
	Update(ctx context.Context, userID, id uuid.UUID, in dto.UpdateTransactionRequest) (*db.Transaction, error)
	Unmatched(ctx context.Context, userID uuid.UUID, offset, limit int) ([]db.MailMessage, int, error)
}

type transactionService struct {
	txns     prepository.TransactionRepository
	messages prepository.MailMessageRepository
}

func NewTransactionService(
	txns prepository.TransactionRepository,
	messages prepository.MailMessageRepository,
) TransactionService {
	return &transactionService{txns: txns, messages: messages}
}

func (s *transactionService) List(
	ctx context.Context,
	userID uuid.UUID,
	filter dto.TransactionFilter,
	offset, limit int,
) ([]db.Transaction, int, error) {
	return s.txns.List(ctx, userID, filter, offset, limit)
}

func (s *transactionService) Update(
	ctx context.Context,
	userID, id uuid.UUID,
	in dto.UpdateTransactionRequest,
) (*db.Transaction, error) {
	txn, err := s.txns.GetByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	fields := make([]string, 0, 6)
	if in.Counterparty != nil {
		txn.Counterparty = *in.Counterparty
		fields = append(fields, "counterparty")
	}
	if in.Category != nil {
		txn.Category = *in.Category
		txn.CategorySource = enum.CategoryManual
		fields = append(fields, "category", "category_source")
	}
	if in.AmountMinor != nil {
		txn.AmountMinor = *in.AmountMinor
		fields = append(fields, "amount_minor")
	}
	if in.NeedsReview != nil {
		txn.NeedsReview = *in.NeedsReview
		fields = append(fields, "needs_review")
	}

	if len(fields) == 0 {
		logger.Warn(ctx, "transaction update carried no changes", zap.String("transaction_id", id.String()))
		return txn, nil
	}

	if in.NeedsReview == nil && txn.NeedsReview {
		txn.NeedsReview = false
		fields = append(fields, "needs_review")
	}

	if err := s.txns.Update(ctx, txn, fields...); err != nil {
		return nil, err
	}
	return txn, nil
}

func (s *transactionService) Unmatched(
	ctx context.Context,
	userID uuid.UUID,
	offset, limit int,
) ([]db.MailMessage, int, error) {
	return s.messages.ListByStatus(ctx, userID, enum.ParseUnmatched, offset, limit)
}

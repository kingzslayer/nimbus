package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/db"
)

type MailSenderRepository interface {
	ListByUser(ctx context.Context, userID uuid.UUID) ([]db.MailSender, error)
	ListEnabled(ctx context.Context, accountID uuid.UUID) ([]db.MailSender, error)
	GetByID(ctx context.Context, userID, id uuid.UUID) (*db.MailSender, error)
	Create(ctx context.Context, sender *db.MailSender) error
	Update(ctx context.Context, sender *db.MailSender, fields ...string) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

type mailSenderRepository struct {
	db *gorm.DB
}

func NewMailSenderRepository(db *gorm.DB) MailSenderRepository {
	return &mailSenderRepository{db: db}
}

func (r *mailSenderRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]db.MailSender, error) {
	var senders []db.MailSender
	err := orm.DB(ctx, r.db).Where("user_id = ?", userID).Order("created_at").Find(&senders).Error
	if err != nil {
		logger.Error(ctx, "list mail senders failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	if len(senders) == 0 {
		logger.Warn(ctx, "user has no sender rules", zap.String("user_id", userID.String()))
	}
	return senders, nil
}

func (r *mailSenderRepository) ListEnabled(ctx context.Context, accountID uuid.UUID) ([]db.MailSender, error) {
	var senders []db.MailSender
	err := orm.DB(ctx, r.db).Where("account_id = ? AND enabled = ?", accountID, true).Find(&senders).Error
	if err != nil {
		logger.Error(ctx, "list enabled mail senders failed",
			zap.String("account_id", accountID.String()),
			zap.Error(err),
		)
		return nil, httperr.From(err)
	}
	if len(senders) == 0 {
		logger.Warn(ctx, "account has no enabled sender rules, nothing to sync",
			zap.String("account_id", accountID.String()),
		)
	}
	return senders, nil
}

func (r *mailSenderRepository) GetByID(ctx context.Context, userID, id uuid.UUID) (*db.MailSender, error) {
	var sender db.MailSender
	err := orm.DB(ctx, r.db).Where("id = ? AND user_id = ?", id, userID).First(&sender).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "mail sender not found",
			zap.String("sender_id", id.String()),
			zap.String("user_id", userID.String()),
		)
		return nil, errs.SenderNotFound
	}
	if err != nil {
		logger.Error(ctx, "get mail sender failed", zap.String("sender_id", id.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	return &sender, nil
}

func (r *mailSenderRepository) Create(ctx context.Context, sender *db.MailSender) error {
	err := orm.DB(ctx, r.db).Create(sender).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		logger.Warn(ctx, "mail sender already exists", zap.String("address", sender.Address))
		return errs.SenderDuplicate
	}
	if err != nil {
		logger.Error(ctx, "create mail sender failed", zap.String("address", sender.Address), zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *mailSenderRepository) Update(ctx context.Context, sender *db.MailSender, fields ...string) error {
	if len(fields) == 0 {
		logger.Warn(ctx, "update mail sender called with no fields", zap.String("sender_id", sender.ID.String()))
		return nil
	}
	if err := orm.DB(ctx, r.db).Model(sender).Select(fields).Updates(sender).Error; err != nil {
		logger.Error(ctx, "update mail sender failed",
			zap.String("sender_id", sender.ID.String()),
			zap.Strings("fields", fields),
			zap.Error(err),
		)
		return httperr.From(err)
	}
	return nil
}

func (r *mailSenderRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	result := orm.DB(ctx, r.db).Where("id = ? AND user_id = ?", id, userID).Delete(&db.MailSender{})
	if result.Error != nil {
		logger.Error(ctx, "delete mail sender failed", zap.String("sender_id", id.String()), zap.Error(result.Error))
		return httperr.From(result.Error)
	}
	if result.RowsAffected == 0 {
		logger.Warn(ctx, "delete mail sender matched no rows",
			zap.String("sender_id", id.String()),
			zap.String("user_id", userID.String()),
		)
		return errs.SenderNotFound
	}
	return nil
}

package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/db"
	"nimbus.ai/services/finance/internal/model/enum"
)

type MailAccountRepository interface {
	GetByUser(ctx context.Context, userID uuid.UUID) (*db.MailAccount, error)
	GetByID(ctx context.Context, id uuid.UUID) (*db.MailAccount, error)
	ListConnected(ctx context.Context) ([]db.MailAccount, error)
	Upsert(ctx context.Context, account *db.MailAccount) error
	Update(ctx context.Context, account *db.MailAccount, fields ...string) error
}

type mailAccountRepository struct {
	db *gorm.DB
}

func NewMailAccountRepository(db *gorm.DB) MailAccountRepository {
	return &mailAccountRepository{db: db}
}

func (r *mailAccountRepository) GetByUser(ctx context.Context, userID uuid.UUID) (*db.MailAccount, error) {
	var account db.MailAccount
	err := orm.DB(ctx, r.db).Where("user_id = ? AND provider = ?", userID, "gmail").First(&account).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "mail account not found for user", zap.String("user_id", userID.String()))
		return nil, errs.AccountNotFound
	}
	if err != nil {
		logger.Error(ctx, "get mail account by user failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	return &account, nil
}

func (r *mailAccountRepository) GetByID(ctx context.Context, id uuid.UUID) (*db.MailAccount, error) {
	var account db.MailAccount
	err := orm.DB(ctx, r.db).Where("id = ?", id).First(&account).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "mail account not found by id", zap.String("account_id", id.String()))
		return nil, errs.AccountNotFound
	}
	if err != nil {
		logger.Error(ctx, "get mail account by id failed", zap.String("account_id", id.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	return &account, nil
}

func (r *mailAccountRepository) ListConnected(ctx context.Context) ([]db.MailAccount, error) {
	var accounts []db.MailAccount
	err := orm.DB(ctx, r.db).Where("status = ?", enum.AccountConnected).Find(&accounts).Error
	if err != nil {
		logger.Error(ctx, "list connected mail accounts failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	if len(accounts) == 0 {
		logger.Warn(ctx, "no connected mail accounts to sync")
	}
	return accounts, nil
}

func (r *mailAccountRepository) Upsert(ctx context.Context, account *db.MailAccount) error {
	err := orm.DB(ctx, r.db).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "provider"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"email", "access_token", "refresh_token", "token_expiry", "status", "updated_at", "updated_by", "deleted_at",
		}),
	}).Create(account).Error
	if err != nil {
		logger.Error(ctx, "upsert mail account failed",
			zap.String("user_id", account.UserID.String()),
			zap.Error(err),
		)
		return httperr.From(err)
	}
	return nil
}

func (r *mailAccountRepository) Update(ctx context.Context, account *db.MailAccount, fields ...string) error {
	if len(fields) == 0 {
		logger.Warn(ctx, "update mail account called with no fields",
			zap.String("account_id", account.ID.String()),
		)
		return nil
	}
	if err := orm.DB(ctx, r.db).Model(account).Select(fields).Updates(account).Error; err != nil {
		logger.Error(ctx, "update mail account failed",
			zap.String("account_id", account.ID.String()),
			zap.Strings("fields", fields),
			zap.Error(err),
		)
		return httperr.From(err)
	}
	return nil
}

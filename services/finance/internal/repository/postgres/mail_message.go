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
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/model/enum"
)

type MailMessageRepository interface {
	ExistingGmailIDs(ctx context.Context, accountID uuid.UUID, gmailIDs []string) (map[string]bool, error)
	GetByID(ctx context.Context, userID, id uuid.UUID) (*db.MailMessage, error)
	ListByStatus(ctx context.Context, userID uuid.UUID, status enum.ParseStatus, offset, limit int) ([]db.MailMessage, int, error)
	Create(ctx context.Context, message *db.MailMessage) error
	Update(ctx context.Context, message *db.MailMessage, fields ...string) error
	Health(ctx context.Context, userID uuid.UUID) (dto.Health, error)
}

type mailMessageRepository struct {
	db *gorm.DB
}

func NewMailMessageRepository(db *gorm.DB) MailMessageRepository {
	return &mailMessageRepository{db: db}
}

func (r *mailMessageRepository) ExistingGmailIDs(ctx context.Context, accountID uuid.UUID, gmailIDs []string) (map[string]bool, error) {
	existing := make(map[string]bool, len(gmailIDs))
	if len(gmailIDs) == 0 {
		logger.Warn(ctx, "existing gmail ids called with an empty list",
			zap.String("account_id", accountID.String()),
		)
		return existing, nil
	}

	var found []string
	err := orm.DB(ctx, r.db).Model(&db.MailMessage{}).
		Where("account_id = ? AND gmail_message_id IN ?", accountID, gmailIDs).
		Pluck("gmail_message_id", &found).Error
	if err != nil {
		logger.Error(ctx, "lookup existing gmail ids failed",
			zap.String("account_id", accountID.String()),
			zap.Int("candidates", len(gmailIDs)),
			zap.Error(err),
		)
		return nil, httperr.From(err)
	}

	for _, id := range found {
		existing[id] = true
	}
	return existing, nil
}

func (r *mailMessageRepository) GetByID(ctx context.Context, userID, id uuid.UUID) (*db.MailMessage, error) {
	var message db.MailMessage
	err := orm.DB(ctx, r.db).Where("id = ? AND user_id = ?", id, userID).First(&message).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "mail message not found",
			zap.String("message_id", id.String()),
			zap.String("user_id", userID.String()),
		)
		return nil, errs.MessageNotFound
	}
	if err != nil {
		logger.Error(ctx, "get mail message failed", zap.String("message_id", id.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	return &message, nil
}

func (r *mailMessageRepository) ListByStatus(
	ctx context.Context,
	userID uuid.UUID,
	status enum.ParseStatus,
	offset, limit int,
) ([]db.MailMessage, int, error) {
	query := orm.DB(ctx, r.db).Model(&db.MailMessage{}).
		Where("user_id = ? AND parse_status = ?", userID, status).
		Session(&gorm.Session{})

	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.Error(ctx, "count mail messages by status failed",
			zap.String("user_id", userID.String()),
			zap.String("status", string(status)),
			zap.Error(err),
		)
		return nil, 0, httperr.From(err)
	}

	var messages []db.MailMessage
	err := query.Order("internal_date DESC").Offset(offset).Limit(limit).Find(&messages).Error
	if err != nil {
		logger.Error(ctx, "list mail messages by status failed",
			zap.String("user_id", userID.String()),
			zap.String("status", string(status)),
			zap.Error(err),
		)
		return nil, 0, httperr.From(err)
	}
	if len(messages) == 0 {
		logger.Warn(ctx, "no mail messages for status",
			zap.String("user_id", userID.String()),
			zap.String("status", string(status)),
		)
	}
	return messages, int(total), nil
}

func (r *mailMessageRepository) Create(ctx context.Context, message *db.MailMessage) error {
	if err := orm.DB(ctx, r.db).Create(message).Error; err != nil {
		logger.Error(ctx, "create mail message failed",
			zap.String("gmail_message_id", message.GmailMessageID),
			zap.Error(err),
		)
		return httperr.From(err)
	}
	return nil
}

func (r *mailMessageRepository) Update(ctx context.Context, message *db.MailMessage, fields ...string) error {
	if len(fields) == 0 {
		logger.Warn(ctx, "update mail message called with no fields",
			zap.String("message_id", message.ID.String()),
		)
		return nil
	}
	if err := orm.DB(ctx, r.db).Model(message).Select(fields).Updates(message).Error; err != nil {
		logger.Error(ctx, "update mail message failed",
			zap.String("message_id", message.ID.String()),
			zap.Strings("fields", fields),
			zap.Error(err),
		)
		return httperr.From(err)
	}
	return nil
}

func (r *mailMessageRepository) Health(ctx context.Context, userID uuid.UUID) (dto.Health, error) {
	var health dto.Health
	err := orm.DB(ctx, r.db).Model(&db.MailMessage{}).
		Select(`COUNT(*) FILTER (WHERE parse_status = 'parsed') AS parsed,
			COUNT(*) FILTER (WHERE parse_status = 'unmatched') AS unmatched,
			COUNT(*) FILTER (WHERE parse_status = 'failed') AS failed,
			COUNT(*) FILTER (WHERE parse_status = 'pending') AS pending,
			MAX(internal_date) AS last_at`).
		Where("user_id = ?", userID).
		Scan(&health).Error
	if err != nil {
		logger.Error(ctx, "mailbox health failed", zap.String("user_id", userID.String()), zap.Error(err))
		return dto.Health{}, httperr.From(err)
	}
	if health.LastAt == nil {
		logger.Warn(ctx, "mailbox has never received a message", zap.String("user_id", userID.String()))
	}
	return health, nil
}

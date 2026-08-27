package db

import (
	"time"

	"github.com/google/uuid"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/services/finance/internal/model/enum"
)

type MailAccount struct {
	ID           uuid.UUID          `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	UserID       uuid.UUID          `gorm:"column:user_id;type:uuid;not null;uniqueIndex:ux_mail_accounts_user_provider"`
	Provider     string             `gorm:"column:provider;type:text;not null;default:gmail;uniqueIndex:ux_mail_accounts_user_provider"`
	Email        string             `gorm:"column:email;type:text;not null"`
	AccessToken  string             `gorm:"column:access_token;type:text;not null;default:''"`
	RefreshToken string             `gorm:"column:refresh_token;type:text;not null;default:''"`
	TokenExpiry  *time.Time         `gorm:"column:token_expiry"`
	HistoryID    uint64             `gorm:"column:history_id;type:bigint;not null;default:0"`
	Status       enum.AccountStatus `gorm:"column:status;type:text;not null;default:connected;check:status IN ('connected','expired','disconnected')"`
	LastSyncedAt *time.Time         `gorm:"column:last_synced_at"`
	orm.FullAudit
}

func (MailAccount) TableName() string { return "mail_accounts" }

func (a MailAccount) AuditFields() map[string]any {
	return map[string]any{
		"email":  a.Email,
		"status": string(a.Status),
	}
}

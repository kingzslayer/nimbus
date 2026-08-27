package db

import (
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"nimbus.ai/pkg/orm"
)

type MailSender struct {
	ID        uuid.UUID `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    uuid.UUID `gorm:"column:user_id;type:uuid;not null;uniqueIndex:ux_mail_senders_user_address"`
	AccountID uuid.UUID `gorm:"column:account_id;type:uuid;not null;index"`
	Address   string    `gorm:"column:address;type:text;not null;uniqueIndex:ux_mail_senders_user_address"`
	Label     string    `gorm:"column:label;type:text;not null;default:''"`
	ParserKey string    `gorm:"column:parser_key;type:text;not null;default:''"`
	Enabled   bool      `gorm:"column:enabled;not null;default:true"`
	orm.FullAudit
}

func (MailSender) TableName() string { return "mail_senders" }

func (s *MailSender) BeforeSave(tx *gorm.DB) error {
	s.Address = strings.ToLower(strings.TrimSpace(s.Address))
	s.Label = strings.TrimSpace(s.Label)
	s.ParserKey = strings.ToLower(strings.TrimSpace(s.ParserKey))
	return nil
}

func (s MailSender) AuditFields() map[string]any {
	return map[string]any{
		"address":    s.Address,
		"label":      s.Label,
		"parser_key": s.ParserKey,
		"enabled":    s.Enabled,
	}
}

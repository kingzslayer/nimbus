package db

import (
	"time"

	"github.com/google/uuid"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/services/finance/internal/model/enum"
)

type MailMessage struct {
	ID             uuid.UUID        `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	UserID         uuid.UUID        `gorm:"column:user_id;type:uuid;not null;index:ix_mail_messages_user_status,priority:1"`
	AccountID      uuid.UUID        `gorm:"column:account_id;type:uuid;not null;uniqueIndex:ux_mail_messages_account_gmail_id,priority:1"`
	GmailMessageID string           `gorm:"column:gmail_message_id;type:text;not null;uniqueIndex:ux_mail_messages_account_gmail_id,priority:2"`
	ThreadID       string           `gorm:"column:thread_id;type:text;not null;default:''"`
	FromAddress    string           `gorm:"column:from_address;type:text;not null;default:''"`
	Subject        string           `gorm:"column:subject;type:text;not null;default:''"`
	Snippet        string           `gorm:"column:snippet;type:text;not null;default:''"`
	InternalDate   time.Time        `gorm:"column:internal_date;not null;index"`
	RawBody        string           `gorm:"column:raw_body;type:text;not null;default:''"`
	ParserKey      string           `gorm:"column:parser_key;type:text;not null;default:''"`
	ParseStatus    enum.ParseStatus `gorm:"column:parse_status;type:text;not null;default:pending;check:parse_status IN ('pending','parsed','unmatched','failed','ignored');index:ix_mail_messages_user_status,priority:2"`
	ParseError     string           `gorm:"column:parse_error;type:text;not null;default:''"`
	ParsedAt       *time.Time       `gorm:"column:parsed_at"`
	orm.FullAudit
}

func (MailMessage) TableName() string { return "mail_messages" }

func (m MailMessage) AuditFields() map[string]any {
	return map[string]any{
		"gmail_message_id": m.GmailMessageID,
		"parse_status":     string(m.ParseStatus),
	}
}

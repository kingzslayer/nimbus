package db

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/services/finance/internal/model/enum"
)

type Transaction struct {
	ID             uuid.UUID           `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	UserID         uuid.UUID           `gorm:"column:user_id;type:uuid;not null;index:ix_transactions_user_occurred,priority:1;index:ix_transactions_user_fingerprint,priority:1"`
	MessageID      uuid.UUID           `gorm:"column:message_id;type:uuid;not null;uniqueIndex"`
	Direction      enum.Direction      `gorm:"column:direction;type:text;not null;check:direction IN ('debit','credit')"`
	AmountMinor    int64               `gorm:"column:amount_minor;type:bigint;not null"`
	Currency       string              `gorm:"column:currency;type:text;not null;default:INR"`
	OccurredAt     time.Time           `gorm:"column:occurred_at;not null;index:ix_transactions_user_occurred,priority:2,sort:desc"`
	Counterparty   string              `gorm:"column:counterparty;type:text;not null;default:''"`
	CounterVPA     string              `gorm:"column:counter_vpa;type:text;not null;default:''"`
	AccountHint    string              `gorm:"column:account_hint;type:text;not null;default:''"`
	Method         enum.Method         `gorm:"column:method;type:text;not null;default:other;check:method IN ('upi','credit_card','debit_card','netbanking','nach','other')"`
	ReferenceNo    string              `gorm:"column:reference_no;type:text;not null;default:'';index"`
	Category       string              `gorm:"column:category;type:text;not null;default:''"`
	CategorySource enum.CategorySource `gorm:"column:category_source;type:text;not null;default:none;check:category_source IN ('none','auto','manual')"`
	Fingerprint    string              `gorm:"column:fingerprint;type:text;not null;default:'';index:ix_transactions_user_fingerprint,priority:2"`
	DedupeStatus   enum.DedupeStatus   `gorm:"column:dedupe_status;type:text;not null;default:unique;check:dedupe_status IN ('unique','open','confirmed','dismissed')"`
	DuplicateOf    *uuid.UUID          `gorm:"column:duplicate_of;type:uuid;index"`
	NeedsReview    bool                `gorm:"column:needs_review;not null;default:false;index"`
	orm.FullAudit
}

func (Transaction) TableName() string { return "transactions" }

func (t *Transaction) BeforeSave(tx *gorm.DB) error {
	t.Counterparty = strings.TrimSpace(t.Counterparty)
	t.CounterVPA = strings.ToLower(strings.TrimSpace(t.CounterVPA))
	t.ReferenceNo = strings.TrimSpace(t.ReferenceNo)
	t.Category = strings.ToLower(strings.TrimSpace(t.Category))
	t.Fingerprint = strings.TrimSpace(t.Fingerprint)
	return nil
}

func (t Transaction) AuditFields() map[string]any {
	return map[string]any{
		"direction":       string(t.Direction),
		"amount_minor":    t.AmountMinor,
		"counterparty":    t.Counterparty,
		"category":        t.Category,
		"category_source": string(t.CategorySource),
		"dedupe_status":   string(t.DedupeStatus),
		"needs_review":    t.NeedsReview,
	}
}

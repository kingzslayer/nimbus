package db

import (
	"time"

	"github.com/google/uuid"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/services/finance/internal/model/enum"
)

type SyncRun struct {
	ID                  uuid.UUID       `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	UserID              uuid.UUID       `gorm:"column:user_id;type:uuid;not null;index:ix_sync_runs_user_queued,priority:1"`
	AccountID           uuid.UUID       `gorm:"column:account_id;type:uuid;not null;index"`
	Kind                enum.SyncKind   `gorm:"column:kind;type:text;not null;check:kind IN ('backfill','incremental','manual')"`
	Status              enum.SyncStatus `gorm:"column:status;type:text;not null;default:queued;check:status IN ('queued','running','completed','failed');index:ix_sync_runs_status"`
	QueuedAt            time.Time       `gorm:"column:queued_at;not null;index:ix_sync_runs_user_queued,priority:2,sort:desc"`
	StartedAt           *time.Time      `gorm:"column:started_at"`
	FinishedAt          *time.Time      `gorm:"column:finished_at"`
	RangeFrom           *time.Time      `gorm:"column:range_from"`
	RangeTo             *time.Time      `gorm:"column:range_to"`
	MessagesSeen        int             `gorm:"column:messages_seen;not null;default:0"`
	MessagesStored      int             `gorm:"column:messages_stored;not null;default:0"`
	MessagesFailed      int             `gorm:"column:messages_failed;not null;default:0"`
	TransactionsCreated int             `gorm:"column:transactions_created;not null;default:0"`
	Unmatched           int             `gorm:"column:unmatched;not null;default:0"`
	Cursor              string          `gorm:"column:cursor;type:text;not null;default:''"`
	Error               string          `gorm:"column:error;type:text;not null;default:''"`
	orm.BaseAudit
}

func (SyncRun) TableName() string { return "sync_runs" }

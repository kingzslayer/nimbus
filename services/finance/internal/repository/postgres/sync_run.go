package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/db"
	"nimbus.ai/services/finance/internal/model/enum"
)

type SyncRunRepository interface {
	Create(ctx context.Context, run *db.SyncRun) error
	Update(ctx context.Context, run *db.SyncRun, fields ...string) error
	GetByID(ctx context.Context, userID, id uuid.UUID) (*db.SyncRun, error)
	ListByUser(ctx context.Context, userID uuid.UUID, limit int) ([]db.SyncRun, error)
	Pending(ctx context.Context, accountID uuid.UUID) (*db.SyncRun, error)
	Claim(ctx context.Context, limit int, staleAfter time.Duration) ([]db.SyncRun, error)
}

type syncRunRepository struct {
	db *gorm.DB
}

func NewSyncRunRepository(db *gorm.DB) SyncRunRepository {
	return &syncRunRepository{db: db}
}

func (r *syncRunRepository) Create(ctx context.Context, run *db.SyncRun) error {
	if err := orm.DB(ctx, r.db).Create(run).Error; err != nil {
		logger.Error(ctx, "create sync run failed",
			zap.String("account_id", run.AccountID.String()),
			zap.String("kind", string(run.Kind)),
			zap.Error(err),
		)
		return httperr.From(err)
	}
	return nil
}

func (r *syncRunRepository) Update(ctx context.Context, run *db.SyncRun, fields ...string) error {
	if len(fields) == 0 {
		logger.Warn(ctx, "update sync run called with no fields", zap.String("run_id", run.ID.String()))
		return nil
	}
	if err := orm.DB(ctx, r.db).Model(run).Select(fields).Updates(run).Error; err != nil {
		logger.Error(ctx, "update sync run failed",
			zap.String("run_id", run.ID.String()),
			zap.Strings("fields", fields),
			zap.Error(err),
		)
		return httperr.From(err)
	}
	return nil
}

func (r *syncRunRepository) GetByID(ctx context.Context, userID, id uuid.UUID) (*db.SyncRun, error) {
	var run db.SyncRun
	err := orm.DB(ctx, r.db).Where("id = ? AND user_id = ?", id, userID).First(&run).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "sync run not found",
			zap.String("run_id", id.String()),
			zap.String("user_id", userID.String()),
		)
		return nil, errs.SyncNotFound
	}
	if err != nil {
		logger.Error(ctx, "get sync run failed", zap.String("run_id", id.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	return &run, nil
}

func (r *syncRunRepository) ListByUser(ctx context.Context, userID uuid.UUID, limit int) ([]db.SyncRun, error) {
	var runs []db.SyncRun
	err := orm.DB(ctx, r.db).Where("user_id = ?", userID).
		Order("queued_at DESC").Limit(limit).Find(&runs).Error
	if err != nil {
		logger.Error(ctx, "list sync runs failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	if len(runs) == 0 {
		logger.Warn(ctx, "user has no sync runs yet", zap.String("user_id", userID.String()))
	}
	return runs, nil
}

func (r *syncRunRepository) Pending(ctx context.Context, accountID uuid.UUID) (*db.SyncRun, error) {
	var run db.SyncRun
	err := orm.DB(ctx, r.db).
		Where("account_id = ? AND status IN ?", accountID, []enum.SyncStatus{enum.SyncQueued, enum.SyncRunning}).
		Order("queued_at DESC").First(&run).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		logger.Error(ctx, "lookup pending sync failed", zap.String("account_id", accountID.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	return &run, nil
}

func (r *syncRunRepository) Claim(ctx context.Context, limit int, staleAfter time.Duration) ([]db.SyncRun, error) {
	reaped := orm.DB(ctx, r.db).Exec(`
		UPDATE sync_runs SET status = ?, updated_at = now()
		WHERE status = ? AND deleted_at IS NULL AND started_at < ?`,
		enum.SyncQueued, enum.SyncRunning, time.Now().UTC().Add(-staleAfter))
	if reaped.Error != nil {
		logger.Error(ctx, "requeueing stale sync runs failed",
			zap.Duration("stale_after", staleAfter),
			zap.Error(reaped.Error),
		)
		return nil, httperr.From(reaped.Error)
	}
	if reaped.RowsAffected > 0 {
		logger.Warn(ctx, "requeued sync runs that were left running",
			zap.Int64("runs", reaped.RowsAffected),
			zap.Duration("stale_after", staleAfter),
		)
	}

	var runs []db.SyncRun
	err := orm.DB(ctx, r.db).Raw(`
		UPDATE sync_runs SET status = ?, started_at = now(), updated_at = now()
		WHERE id IN (
			SELECT id FROM sync_runs
			WHERE status = ? AND deleted_at IS NULL
			ORDER BY queued_at
			LIMIT ?
			FOR UPDATE SKIP LOCKED
		)
		RETURNING *`, enum.SyncRunning, enum.SyncQueued, limit).Scan(&runs).Error
	if err != nil {
		logger.Error(ctx, "claiming queued sync runs failed", zap.Int("limit", limit), zap.Error(err))
		return nil, httperr.From(err)
	}
	if len(runs) == 0 {
		logger.Debug(ctx, "no queued sync runs to claim")
	}
	return runs, nil
}

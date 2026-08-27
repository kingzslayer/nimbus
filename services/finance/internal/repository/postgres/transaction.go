package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/db"
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/model/enum"
)

var allowedBuckets = map[dto.Bucket]bool{
	dto.BucketDay:   true,
	dto.BucketWeek:  true,
	dto.BucketMonth: true,
}

type TransactionRepository interface {
	UpsertByMessage(ctx context.Context, txn *db.Transaction) error
	GetByID(ctx context.Context, userID, id uuid.UUID) (*db.Transaction, error)
	Update(ctx context.Context, txn *db.Transaction, fields ...string) error
	List(ctx context.Context, userID uuid.UUID, filter dto.TransactionFilter, offset, limit int) ([]db.Transaction, int, error)
	Summary(ctx context.Context, userID uuid.UUID, from, to time.Time) (dto.Summary, error)
	Series(ctx context.Context, userID uuid.UUID, from, to time.Time, bucket dto.Bucket, timezone string) ([]dto.SeriesPoint, error)
	Merchants(ctx context.Context, userID uuid.UUID, from, to time.Time, limit int) ([]dto.Group, error)
	Categories(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]dto.Group, error)
	ListForRules(ctx context.Context, userID uuid.UUID, offset, limit int) ([]db.Transaction, error)
	UpdateCategories(ctx context.Context, userID uuid.UUID, ids []uuid.UUID, category string) error
	CountRuleMatches(ctx context.Context, userID uuid.UUID, pattern string) (int64, error)
	FindTwin(ctx context.Context, txn *db.Transaction, window time.Duration) (*db.Transaction, bool, error)
	ListOpenDuplicates(ctx context.Context, userID uuid.UUID, offset, limit int) ([]db.Transaction, int, error)
	DuplicateImpact(ctx context.Context, userID uuid.UUID, from, to time.Time) (dto.Summary, error)
	CategoryDeltas(ctx context.Context, userID uuid.UUID, from, to, prevFrom time.Time) ([]dto.CategoryDelta, error)
	Recurring(ctx context.Context, userID uuid.UUID, since time.Time, minCount int) ([]dto.Recurring, error)
	Outliers(ctx context.Context, userID uuid.UUID, from, to time.Time, basis, minCount, limit int) ([]dto.Outlier, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) UpsertByMessage(ctx context.Context, txn *db.Transaction) error {
	err := orm.DB(ctx, r.db).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "message_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"direction", "amount_minor", "currency", "occurred_at", "counterparty",
			"counter_vpa", "account_hint", "method", "reference_no", "needs_review",
			"fingerprint", "updated_at", "updated_by", "deleted_at",
		}),
	}).Create(txn).Error
	if err != nil {
		logger.Error(ctx, "upsert transaction failed",
			zap.String("message_id", txn.MessageID.String()),
			zap.Error(err),
		)
		return httperr.From(err)
	}
	return nil
}

func (r *transactionRepository) GetByID(ctx context.Context, userID, id uuid.UUID) (*db.Transaction, error) {
	var txn db.Transaction
	err := orm.DB(ctx, r.db).Where("id = ? AND user_id = ?", id, userID).First(&txn).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "transaction not found",
			zap.String("transaction_id", id.String()),
			zap.String("user_id", userID.String()),
		)
		return nil, errs.TransactionNotFound
	}
	if err != nil {
		logger.Error(ctx, "get transaction failed", zap.String("transaction_id", id.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	return &txn, nil
}

func (r *transactionRepository) Update(ctx context.Context, txn *db.Transaction, fields ...string) error {
	if len(fields) == 0 {
		logger.Warn(ctx, "update transaction called with no fields",
			zap.String("transaction_id", txn.ID.String()),
		)
		return nil
	}
	if err := orm.DB(ctx, r.db).Model(txn).Select(fields).Updates(txn).Error; err != nil {
		logger.Error(ctx, "update transaction failed",
			zap.String("transaction_id", txn.ID.String()),
			zap.Strings("fields", fields),
			zap.Error(err),
		)
		return httperr.From(err)
	}
	return nil
}

func (r *transactionRepository) List(
	ctx context.Context,
	userID uuid.UUID,
	filter dto.TransactionFilter,
	offset, limit int,
) ([]db.Transaction, int, error) {
	q := orm.DB(ctx, r.db).Model(&db.Transaction{}).Where("user_id = ?", userID)

	if filter.From != nil {
		q = q.Where("occurred_at >= ?", *filter.From)
	}
	if filter.To != nil {
		q = q.Where("occurred_at < ?", *filter.To)
	}
	if filter.Direction != "" {
		q = q.Where("direction = ?", filter.Direction)
	}
	if filter.Method != "" {
		q = q.Where("method = ?", filter.Method)
	}
	if filter.Category != "" {
		q = q.Where("category = ?", filter.Category)
	}
	if filter.Uncategorised {
		q = q.Where("category = ?", "")
	}
	if filter.NeedsReview != nil {
		q = q.Where("needs_review = ?", *filter.NeedsReview)
	}
	if filter.DedupeStatus != "" {
		q = q.Where("dedupe_status = ?", filter.DedupeStatus)
	} else if !filter.IncludeDuplicates {
		q = q.Where("dedupe_status <> ?", enum.DedupeConfirmed)
	}
	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		q = q.Where("counterparty ILIKE ? OR counter_vpa ILIKE ? OR reference_no ILIKE ?", like, like, like)
	}
	q = q.Session(&gorm.Session{})

	var total int64
	if err := q.Count(&total).Error; err != nil {
		logger.Error(ctx, "count transactions failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, 0, httperr.From(err)
	}

	var transactions []db.Transaction
	if err := q.Order("occurred_at DESC").Offset(offset).Limit(limit).Find(&transactions).Error; err != nil {
		logger.Error(ctx, "list transactions failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, 0, httperr.From(err)
	}
	if len(transactions) == 0 {
		logger.Warn(ctx, "no transactions matched filter", zap.String("user_id", userID.String()))
	}
	return transactions, int(total), nil
}

func (r *transactionRepository) Summary(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
) (dto.Summary, error) {
	var summary dto.Summary
	err := orm.DB(ctx, r.db).Model(&db.Transaction{}).
		Select(`COALESCE(SUM(CASE WHEN direction = 'debit' THEN amount_minor ELSE 0 END), 0) AS out_minor,
			COALESCE(SUM(CASE WHEN direction = 'credit' THEN amount_minor ELSE 0 END), 0) AS in_minor,
			COUNT(*) AS count`).
		Where("user_id = ? AND occurred_at >= ? AND occurred_at < ? AND dedupe_status <> ?",
			userID, from, to, enum.DedupeConfirmed).
		Scan(&summary).Error
	if err != nil {
		logger.Error(ctx, "transaction summary failed",
			zap.String("user_id", userID.String()),
			zap.Time("from", from),
			zap.Time("to", to),
			zap.Error(err),
		)
		return dto.Summary{}, httperr.From(err)
	}
	if summary.Count == 0 {
		logger.Warn(ctx, "transaction summary is empty",
			zap.String("user_id", userID.String()),
			zap.Time("from", from),
			zap.Time("to", to),
		)
	}
	return summary, nil
}

func (r *transactionRepository) Series(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
	bucket dto.Bucket,
	timezone string,
) ([]dto.SeriesPoint, error) {
	if !allowedBuckets[bucket] {
		logger.Warn(ctx, "unsupported series bucket, falling back to day", zap.String("bucket", string(bucket)))
		bucket = dto.BucketDay
	}

	var points []dto.SeriesPoint
	err := orm.DB(ctx, r.db).Model(&db.Transaction{}).
		Select(`date_trunc(?, occurred_at AT TIME ZONE ?) AT TIME ZONE ? AS bucket,
			COALESCE(SUM(CASE WHEN direction = 'debit' THEN amount_minor ELSE 0 END), 0) AS out_minor,
			COALESCE(SUM(CASE WHEN direction = 'credit' THEN amount_minor ELSE 0 END), 0) AS in_minor,
			COUNT(*) AS count`, string(bucket), timezone, timezone).
		Where("user_id = ? AND occurred_at >= ? AND occurred_at < ? AND dedupe_status <> ?",
			userID, from, to, enum.DedupeConfirmed).
		Group("bucket").Order("bucket").Scan(&points).Error
	if err != nil {
		logger.Error(ctx, "transaction series failed",
			zap.String("user_id", userID.String()),
			zap.String("bucket", string(bucket)),
			zap.Error(err),
		)
		return nil, httperr.From(err)
	}
	if len(points) == 0 {
		logger.Warn(ctx, "transaction series is empty", zap.String("user_id", userID.String()))
	}
	return points, nil
}

func (r *transactionRepository) Merchants(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
	limit int,
) ([]dto.Group, error) {
	var groups []dto.Group
	err := orm.DB(ctx, r.db).Model(&db.Transaction{}).
		Select("counterparty AS label, SUM(amount_minor) AS total_minor, COUNT(*) AS count").
		Where(`user_id = ? AND occurred_at >= ? AND occurred_at < ?
			AND direction = ? AND counterparty <> '' AND dedupe_status <> ?`,
			userID, from, to, enum.DirectionDebit, enum.DedupeConfirmed).
		Group("counterparty").Order("total_minor DESC").Limit(limit).Scan(&groups).Error
	if err != nil {
		logger.Error(ctx, "merchant breakdown failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	if len(groups) == 0 {
		logger.Warn(ctx, "merchant breakdown is empty", zap.String("user_id", userID.String()))
	}
	return groups, nil
}

func (r *transactionRepository) Categories(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
) ([]dto.Group, error) {
	var groups []dto.Group
	err := orm.DB(ctx, r.db).Model(&db.Transaction{}).
		Select(`COALESCE(NULLIF(category, ''), 'uncategorised') AS label,
			SUM(amount_minor) AS total_minor, COUNT(*) AS count`).
		Where("user_id = ? AND occurred_at >= ? AND occurred_at < ? AND direction = ? AND dedupe_status <> ?",
			userID, from, to, enum.DirectionDebit, enum.DedupeConfirmed).
		Group("label").Order("total_minor DESC").Scan(&groups).Error
	if err != nil {
		logger.Error(ctx, "category breakdown failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	if len(groups) == 0 {
		logger.Warn(ctx, "category breakdown is empty", zap.String("user_id", userID.String()))
	}
	return groups, nil
}

func (r *transactionRepository) ListForRules(
	ctx context.Context,
	userID uuid.UUID,
	offset, limit int,
) ([]db.Transaction, error) {
	var transactions []db.Transaction
	err := orm.DB(ctx, r.db).
		Where("user_id = ? AND category_source <> ?", userID, enum.CategoryManual).
		Order("id").Offset(offset).Limit(limit).Find(&transactions).Error
	if err != nil {
		logger.Error(ctx, "list transactions for rules failed",
			zap.String("user_id", userID.String()),
			zap.Error(err),
		)
		return nil, httperr.From(err)
	}
	if len(transactions) == 0 {
		logger.Warn(ctx, "no transactions are open to rule filing", zap.String("user_id", userID.String()))
	}
	return transactions, nil
}

func (r *transactionRepository) UpdateCategories(
	ctx context.Context,
	userID uuid.UUID,
	ids []uuid.UUID,
	category string,
) error {
	if len(ids) == 0 {
		logger.Warn(ctx, "update categories called with no ids", zap.String("user_id", userID.String()))
		return nil
	}

	result := orm.DB(ctx, r.db).Model(&db.Transaction{}).
		Where("id IN ? AND user_id = ? AND category_source <> ?", ids, userID, enum.CategoryManual).
		Updates(map[string]any{"category": category, "category_source": enum.CategoryAuto})
	if result.Error != nil {
		logger.Error(ctx, "update categories failed",
			zap.String("user_id", userID.String()),
			zap.String("category", category),
			zap.Int("ids", len(ids)),
			zap.Error(result.Error),
		)
		return httperr.From(result.Error)
	}
	if result.RowsAffected == 0 {
		logger.Warn(ctx, "update categories matched no rows",
			zap.String("user_id", userID.String()),
			zap.String("category", category),
		)
	}
	return nil
}

func (r *transactionRepository) CountRuleMatches(
	ctx context.Context,
	userID uuid.UUID,
	pattern string,
) (int64, error) {
	if pattern == "" {
		logger.Warn(ctx, "count rule matches called with an empty pattern",
			zap.String("user_id", userID.String()),
		)
		return 0, nil
	}

	like := "%" + pattern + "%"
	var total int64
	err := orm.DB(ctx, r.db).Model(&db.Transaction{}).
		Where("user_id = ? AND (LOWER(counterparty) LIKE ? OR LOWER(counter_vpa) LIKE ?)", userID, like, like).
		Count(&total).Error
	if err != nil {
		logger.Error(ctx, "count rule matches failed",
			zap.String("user_id", userID.String()),
			zap.String("pattern", pattern),
			zap.Error(err),
		)
		return 0, httperr.From(err)
	}
	return total, nil
}

func (r *transactionRepository) FindTwin(
	ctx context.Context,
	txn *db.Transaction,
	window time.Duration,
) (*db.Transaction, bool, error) {
	if txn.ReferenceNo != "" {
		var hard db.Transaction
		err := orm.DB(ctx, r.db).
			Where("user_id = ? AND id <> ? AND reference_no = ? AND amount_minor = ?",
				txn.UserID, txn.ID, txn.ReferenceNo, txn.AmountMinor).
			Order("occurred_at").First(&hard).Error
		if err == nil {
			return &hard, true, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Error(ctx, "reference duplicate lookup failed",
				zap.String("transaction_id", txn.ID.String()),
				zap.String("reference_no", txn.ReferenceNo),
				zap.Error(err),
			)
			return nil, false, httperr.From(err)
		}
	}

	if txn.Fingerprint == "" {
		logger.Warn(ctx, "transaction has no fingerprint, skipping the soft duplicate check",
			zap.String("transaction_id", txn.ID.String()),
		)
		return nil, false, nil
	}

	var soft db.Transaction
	err := orm.DB(ctx, r.db).
		Where(`user_id = ? AND id <> ? AND fingerprint = ?
			AND occurred_at BETWEEN ? AND ? AND dedupe_status <> ?`,
			txn.UserID, txn.ID, txn.Fingerprint,
			txn.OccurredAt.Add(-window), txn.OccurredAt.Add(window), enum.DedupeConfirmed).
		Order("occurred_at").First(&soft).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		logger.Error(ctx, "fingerprint duplicate lookup failed",
			zap.String("transaction_id", txn.ID.String()),
			zap.String("fingerprint", txn.Fingerprint),
			zap.Error(err),
		)
		return nil, false, httperr.From(err)
	}
	return &soft, false, nil
}

func (r *transactionRepository) ListOpenDuplicates(
	ctx context.Context,
	userID uuid.UUID,
	offset, limit int,
) ([]db.Transaction, int, error) {
	q := orm.DB(ctx, r.db).Model(&db.Transaction{}).
		Where("user_id = ? AND dedupe_status = ?", userID, enum.DedupeOpen).
		Session(&gorm.Session{})

	var total int64
	if err := q.Count(&total).Error; err != nil {
		logger.Error(ctx, "count open duplicates failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, 0, httperr.From(err)
	}

	var transactions []db.Transaction
	err := q.Order("occurred_at DESC").Offset(offset).Limit(limit).Find(&transactions).Error
	if err != nil {
		logger.Error(ctx, "list open duplicates failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, 0, httperr.From(err)
	}
	if len(transactions) == 0 {
		logger.Warn(ctx, "no duplicates are waiting on a decision", zap.String("user_id", userID.String()))
	}
	return transactions, int(total), nil
}

func (r *transactionRepository) DuplicateImpact(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
) (dto.Summary, error) {
	var summary dto.Summary
	err := orm.DB(ctx, r.db).Model(&db.Transaction{}).
		Select(`COALESCE(SUM(CASE WHEN direction = 'debit' THEN amount_minor ELSE 0 END), 0) AS out_minor,
			COALESCE(SUM(CASE WHEN direction = 'credit' THEN amount_minor ELSE 0 END), 0) AS in_minor,
			COUNT(*) AS count`).
		Where("user_id = ? AND occurred_at >= ? AND occurred_at < ? AND dedupe_status = ?",
			userID, from, to, enum.DedupeConfirmed).
		Scan(&summary).Error
	if err != nil {
		logger.Error(ctx, "duplicate impact failed", zap.String("user_id", userID.String()), zap.Error(err))
		return dto.Summary{}, httperr.From(err)
	}
	if summary.Count == 0 {
		logger.Warn(ctx, "no confirmed duplicates in this window", zap.String("user_id", userID.String()))
	}
	return summary, nil
}

func (r *transactionRepository) CategoryDeltas(
	ctx context.Context,
	userID uuid.UUID,
	from, to, prevFrom time.Time,
) ([]dto.CategoryDelta, error) {
	var deltas []dto.CategoryDelta
	err := orm.DB(ctx, r.db).Model(&db.Transaction{}).
		Select(`COALESCE(NULLIF(category, ''), 'uncategorised') AS label,
			COALESCE(SUM(CASE WHEN occurred_at >= ? THEN amount_minor ELSE 0 END), 0) AS current_minor,
			COALESCE(SUM(CASE WHEN occurred_at < ? THEN amount_minor ELSE 0 END), 0) AS previous_minor,
			COUNT(*) FILTER (WHERE occurred_at >= ?) AS count`, from, from, from).
		Where(`user_id = ? AND direction = ? AND dedupe_status <> ?
			AND occurred_at >= ? AND occurred_at < ?`,
			userID, enum.DirectionDebit, enum.DedupeConfirmed, prevFrom, to).
		Group("label").Scan(&deltas).Error
	if err != nil {
		logger.Error(ctx, "category deltas failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	if len(deltas) == 0 {
		logger.Warn(ctx, "category deltas are empty", zap.String("user_id", userID.String()))
	}
	return deltas, nil
}

func (r *transactionRepository) Recurring(
	ctx context.Context,
	userID uuid.UUID,
	since time.Time,
	minCount int,
) ([]dto.Recurring, error) {
	var recurring []dto.Recurring
	err := orm.DB(ctx, r.db).Model(&db.Transaction{}).
		Select(`counterparty AS label,
			ROUND(AVG(amount_minor))::bigint AS amount_minor,
			COUNT(*) AS count,
			MAX(occurred_at) AS last_at,
			EXTRACT(EPOCH FROM (MAX(occurred_at) - MIN(occurred_at)))
				/ NULLIF(COUNT(*) - 1, 0) / 86400 AS interval_days`).
		Where(`user_id = ? AND direction = ? AND counterparty <> ''
			AND dedupe_status <> ? AND occurred_at >= ?`,
			userID, enum.DirectionDebit, enum.DedupeConfirmed, since).
		Group("counterparty").
		Having(`COUNT(*) >= ? AND STDDEV_POP(amount_minor) <= AVG(amount_minor) * 0.15
			AND EXTRACT(EPOCH FROM (MAX(occurred_at) - MIN(occurred_at)))
				/ NULLIF(COUNT(*) - 1, 0) / 86400 BETWEEN 24 AND 36`, minCount).
		Order("amount_minor DESC").Scan(&recurring).Error
	if err != nil {
		logger.Error(ctx, "recurring detection failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	if len(recurring) == 0 {
		logger.Warn(ctx, "no recurring payments detected", zap.String("user_id", userID.String()))
	}
	return recurring, nil
}

func (r *transactionRepository) Outliers(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
	basis, minCount, limit int,
) ([]dto.Outlier, error) {
	var outliers []dto.Outlier
	err := orm.DB(ctx, r.db).Raw(`
		WITH history AS (
			SELECT counterparty, AVG(amount_minor) AS mean, COUNT(*) AS seen
			FROM transactions
			WHERE user_id = ? AND direction = ? AND counterparty <> ''
				AND dedupe_status <> ? AND deleted_at IS NULL
			GROUP BY counterparty
		)
		SELECT t.id::text AS id, t.counterparty AS label, t.amount_minor,
			ROUND(h.mean)::bigint AS typical_minor, t.occurred_at
		FROM transactions t
		JOIN history h ON h.counterparty = t.counterparty
		WHERE t.user_id = ? AND t.direction = ? AND t.dedupe_status <> ? AND t.deleted_at IS NULL
			AND t.occurred_at >= ? AND t.occurred_at < ?
			AND h.seen >= ? AND t.amount_minor * 100 > h.mean * ?
		ORDER BY t.amount_minor DESC
		LIMIT ?`,
		userID, enum.DirectionDebit, enum.DedupeConfirmed,
		userID, enum.DirectionDebit, enum.DedupeConfirmed,
		from, to, minCount, basis, limit,
	).Scan(&outliers).Error
	if err != nil {
		logger.Error(ctx, "outlier detection failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	if len(outliers) == 0 {
		logger.Warn(ctx, "no outliers in this window", zap.String("user_id", userID.String()))
	}
	return outliers, nil
}

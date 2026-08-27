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

type CategoryRepository interface {
	ListCategories(ctx context.Context, userID uuid.UUID) ([]db.Category, error)
	GetCategory(ctx context.Context, userID, id uuid.UUID) (*db.Category, error)
	CreateCategory(ctx context.Context, category *db.Category) error
	UpdateCategory(ctx context.Context, category *db.Category, fields ...string) error
	DeleteCategory(ctx context.Context, userID, id uuid.UUID) error
	CountCategories(ctx context.Context, userID uuid.UUID) (int64, error)

	ListRules(ctx context.Context, userID uuid.UUID) ([]db.CategoryRule, error)
	ListEnabledRules(ctx context.Context, userID uuid.UUID) ([]db.CategoryRule, error)
	GetRule(ctx context.Context, userID, id uuid.UUID) (*db.CategoryRule, error)
	CreateRule(ctx context.Context, rule *db.CategoryRule) error
	UpdateRule(ctx context.Context, rule *db.CategoryRule, fields ...string) error
	DeleteRule(ctx context.Context, userID, id uuid.UUID) error

	SeedCategories(ctx context.Context, categories []db.Category) error
	SeedRules(ctx context.Context, rules []db.CategoryRule) error
}

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) ListCategories(ctx context.Context, userID uuid.UUID) ([]db.Category, error) {
	var categories []db.Category
	err := orm.DB(ctx, r.db).Where("user_id = ?", userID).Order("slot, name").Find(&categories).Error
	if err != nil {
		logger.Error(ctx, "list categories failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	if len(categories) == 0 {
		logger.Warn(ctx, "user has no categories, nothing to file against",
			zap.String("user_id", userID.String()),
		)
	}
	return categories, nil
}

func (r *categoryRepository) GetCategory(ctx context.Context, userID, id uuid.UUID) (*db.Category, error) {
	var category db.Category
	err := orm.DB(ctx, r.db).Where("id = ? AND user_id = ?", id, userID).First(&category).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "category not found",
			zap.String("category_id", id.String()),
			zap.String("user_id", userID.String()),
		)
		return nil, errs.CategoryNotFound
	}
	if err != nil {
		logger.Error(ctx, "get category failed", zap.String("category_id", id.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	return &category, nil
}

func (r *categoryRepository) CreateCategory(ctx context.Context, category *db.Category) error {
	err := orm.DB(ctx, r.db).Create(category).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		logger.Warn(ctx, "category already exists", zap.String("name", category.Name))
		return errs.CategoryDuplicate
	}
	if err != nil {
		logger.Error(ctx, "create category failed", zap.String("name", category.Name), zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *categoryRepository) UpdateCategory(ctx context.Context, category *db.Category, fields ...string) error {
	if len(fields) == 0 {
		logger.Warn(ctx, "update category called with no fields", zap.String("category_id", category.ID.String()))
		return nil
	}
	err := orm.DB(ctx, r.db).Model(category).Select(fields).Updates(category).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		logger.Warn(ctx, "category rename collides with an existing name", zap.String("name", category.Name))
		return errs.CategoryDuplicate
	}
	if err != nil {
		logger.Error(ctx, "update category failed",
			zap.String("category_id", category.ID.String()),
			zap.Strings("fields", fields),
			zap.Error(err),
		)
		return httperr.From(err)
	}
	return nil
}

func (r *categoryRepository) DeleteCategory(ctx context.Context, userID, id uuid.UUID) error {
	result := orm.DB(ctx, r.db).Where("id = ? AND user_id = ?", id, userID).Delete(&db.Category{})
	if result.Error != nil {
		logger.Error(ctx, "delete category failed", zap.String("category_id", id.String()), zap.Error(result.Error))
		return httperr.From(result.Error)
	}
	if result.RowsAffected == 0 {
		logger.Warn(ctx, "delete category matched no rows",
			zap.String("category_id", id.String()),
			zap.String("user_id", userID.String()),
		)
		return errs.CategoryNotFound
	}
	return nil
}

func (r *categoryRepository) CountCategories(ctx context.Context, userID uuid.UUID) (int64, error) {
	var total int64
	err := orm.DB(ctx, r.db).Model(&db.Category{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		logger.Error(ctx, "count categories failed", zap.String("user_id", userID.String()), zap.Error(err))
		return 0, httperr.From(err)
	}
	return total, nil
}

func (r *categoryRepository) ListRules(ctx context.Context, userID uuid.UUID) ([]db.CategoryRule, error) {
	var rules []db.CategoryRule
	err := orm.DB(ctx, r.db).Where("user_id = ?", userID).Order("priority, pattern").Find(&rules).Error
	if err != nil {
		logger.Error(ctx, "list category rules failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	if len(rules) == 0 {
		logger.Warn(ctx, "user has no category rules, nothing will file itself",
			zap.String("user_id", userID.String()),
		)
	}
	return rules, nil
}

func (r *categoryRepository) ListEnabledRules(ctx context.Context, userID uuid.UUID) ([]db.CategoryRule, error) {
	var rules []db.CategoryRule
	err := orm.DB(ctx, r.db).
		Where("user_id = ? AND enabled = ?", userID, true).
		Order("priority, pattern").
		Find(&rules).Error
	if err != nil {
		logger.Error(ctx, "list enabled category rules failed",
			zap.String("user_id", userID.String()),
			zap.Error(err),
		)
		return nil, httperr.From(err)
	}
	if len(rules) == 0 {
		logger.Warn(ctx, "no enabled category rules, transactions will land uncategorised",
			zap.String("user_id", userID.String()),
		)
	}
	return rules, nil
}

func (r *categoryRepository) GetRule(ctx context.Context, userID, id uuid.UUID) (*db.CategoryRule, error) {
	var rule db.CategoryRule
	err := orm.DB(ctx, r.db).Where("id = ? AND user_id = ?", id, userID).First(&rule).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "category rule not found",
			zap.String("rule_id", id.String()),
			zap.String("user_id", userID.String()),
		)
		return nil, errs.RuleNotFound
	}
	if err != nil {
		logger.Error(ctx, "get category rule failed", zap.String("rule_id", id.String()), zap.Error(err))
		return nil, httperr.From(err)
	}
	return &rule, nil
}

func (r *categoryRepository) CreateRule(ctx context.Context, rule *db.CategoryRule) error {
	err := orm.DB(ctx, r.db).Create(rule).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		logger.Warn(ctx, "category rule already exists", zap.String("pattern", rule.Pattern))
		return errs.RuleDuplicate
	}
	if err != nil {
		logger.Error(ctx, "create category rule failed", zap.String("pattern", rule.Pattern), zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *categoryRepository) UpdateRule(ctx context.Context, rule *db.CategoryRule, fields ...string) error {
	if len(fields) == 0 {
		logger.Warn(ctx, "update category rule called with no fields", zap.String("rule_id", rule.ID.String()))
		return nil
	}
	err := orm.DB(ctx, r.db).Model(rule).Select(fields).Updates(rule).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		logger.Warn(ctx, "category rule edit collides with an existing pattern", zap.String("pattern", rule.Pattern))
		return errs.RuleDuplicate
	}
	if err != nil {
		logger.Error(ctx, "update category rule failed",
			zap.String("rule_id", rule.ID.String()),
			zap.Strings("fields", fields),
			zap.Error(err),
		)
		return httperr.From(err)
	}
	return nil
}

func (r *categoryRepository) DeleteRule(ctx context.Context, userID, id uuid.UUID) error {
	result := orm.DB(ctx, r.db).Where("id = ? AND user_id = ?", id, userID).Delete(&db.CategoryRule{})
	if result.Error != nil {
		logger.Error(ctx, "delete category rule failed", zap.String("rule_id", id.String()), zap.Error(result.Error))
		return httperr.From(result.Error)
	}
	if result.RowsAffected == 0 {
		logger.Warn(ctx, "delete category rule matched no rows",
			zap.String("rule_id", id.String()),
			zap.String("user_id", userID.String()),
		)
		return errs.RuleNotFound
	}
	return nil
}

func (r *categoryRepository) SeedCategories(ctx context.Context, categories []db.Category) error {
	if len(categories) == 0 {
		logger.Warn(ctx, "seed categories called with an empty set")
		return nil
	}
	err := orm.DB(ctx, r.db).Create(&categories).Error
	if err != nil {
		logger.Error(ctx, "seed categories failed", zap.Int("count", len(categories)), zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *categoryRepository) SeedRules(ctx context.Context, rules []db.CategoryRule) error {
	if len(rules) == 0 {
		logger.Warn(ctx, "seed category rules called with an empty set")
		return nil
	}
	err := orm.DB(ctx, r.db).Create(&rules).Error
	if err != nil {
		logger.Error(ctx, "seed category rules failed", zap.Int("count", len(rules)), zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

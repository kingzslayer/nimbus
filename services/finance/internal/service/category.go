package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/config"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/db"
	"nimbus.ai/services/finance/internal/model/dto"
	prepository "nimbus.ai/services/finance/internal/repository/postgres"
	"nimbus.ai/services/finance/internal/utils"
)

type CategoryService interface {
	ListCategories(ctx context.Context, userID uuid.UUID) ([]db.Category, error)
	CreateCategory(ctx context.Context, userID uuid.UUID, in dto.CreateCategoryRequest) (*db.Category, error)
	UpdateCategory(ctx context.Context, userID, id uuid.UUID, in dto.UpdateCategoryRequest) (*db.Category, error)
	DeleteCategory(ctx context.Context, userID, id uuid.UUID) error

	ListRules(ctx context.Context, userID uuid.UUID) ([]db.CategoryRule, []int, error)
	CreateRule(ctx context.Context, userID uuid.UUID, in dto.CreateRuleRequest) (*db.CategoryRule, error)
	UpdateRule(ctx context.Context, userID, id uuid.UUID, in dto.UpdateRuleRequest) (*db.CategoryRule, error)
	DeleteRule(ctx context.Context, userID, id uuid.UUID) error

	Rerun(ctx context.Context, userID uuid.UUID) (dto.ApplyRulesResponse, error)
}

type categoryService struct {
	cfg        *config.RulesConfig
	categories prepository.CategoryRepository
	txns       prepository.TransactionRepository
}

func NewCategoryService(
	cfg *config.RulesConfig,
	categories prepository.CategoryRepository,
	txns prepository.TransactionRepository,
) CategoryService {
	return &categoryService{cfg: cfg, categories: categories, txns: txns}
}

func (s *categoryService) ListCategories(ctx context.Context, userID uuid.UUID) ([]db.Category, error) {
	return s.categories.ListCategories(ctx, userID)
}

func (s *categoryService) CreateCategory(
	ctx context.Context,
	userID uuid.UUID,
	in dto.CreateCategoryRequest,
) (*db.Category, error) {
	name := strings.ToLower(strings.TrimSpace(in.Name))
	if name == "" {
		logger.Warn(ctx, "category create carried an empty name", zap.String("user_id", userID.String()))
		return nil, errs.CategoryNameEmpty
	}

	category := &db.Category{UserID: userID, Name: name, Slot: in.Slot}
	if err := s.categories.CreateCategory(ctx, category); err != nil {
		return nil, err
	}

	logger.Info(ctx, "category added", zap.String("user_id", userID.String()), zap.String("name", name))
	return category, nil
}

func (s *categoryService) UpdateCategory(
	ctx context.Context,
	userID, id uuid.UUID,
	in dto.UpdateCategoryRequest,
) (*db.Category, error) {
	category, err := s.categories.GetCategory(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	fields := make([]string, 0, 2)
	if in.Name != nil {
		if category.Seeded {
			logger.Warn(ctx, "refusing to rename a seeded category",
				zap.String("category_id", id.String()),
				zap.String("name", category.Name),
			)
			return nil, errs.CategorySeeded
		}
		name := strings.ToLower(strings.TrimSpace(*in.Name))
		if name == "" {
			logger.Warn(ctx, "category rename carried an empty name", zap.String("category_id", id.String()))
			return nil, errs.CategoryNameEmpty
		}
		category.Name = name
		fields = append(fields, "name")
	}
	if in.Slot != nil {
		category.Slot = *in.Slot
		fields = append(fields, "slot")
	}

	if len(fields) == 0 {
		logger.Warn(ctx, "category update carried no changes", zap.String("category_id", id.String()))
		return category, nil
	}

	if err := s.categories.UpdateCategory(ctx, category, fields...); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *categoryService) DeleteCategory(ctx context.Context, userID, id uuid.UUID) error {
	return s.categories.DeleteCategory(ctx, userID, id)
}

func (s *categoryService) ListRules(
	ctx context.Context,
	userID uuid.UUID,
) ([]db.CategoryRule, []int, error) {
	rules, err := s.categories.ListRules(ctx, userID)
	if err != nil {
		return nil, nil, err
	}

	matches := make([]int, 0, len(rules))
	for _, rule := range rules {
		total, err := s.txns.CountRuleMatches(ctx, userID, rule.Pattern)
		if err != nil {
			return nil, nil, err
		}
		matches = append(matches, int(total))
	}
	return rules, matches, nil
}

func (s *categoryService) CreateRule(
	ctx context.Context,
	userID uuid.UUID,
	in dto.CreateRuleRequest,
) (*db.CategoryRule, error) {
	pattern := strings.ToLower(strings.TrimSpace(in.Pattern))
	if pattern == "" {
		logger.Warn(ctx, "rule create carried an empty pattern", zap.String("user_id", userID.String()))
		return nil, errs.RulePatternEmpty
	}

	category := strings.ToLower(strings.TrimSpace(in.Category))
	if category == "" {
		logger.Warn(ctx, "rule create carried an empty category", zap.String("user_id", userID.String()))
		return nil, errs.CategoryNameEmpty
	}

	priority := in.Priority
	if priority == 0 {
		priority = s.cfg.Priority()
	}

	rule := &db.CategoryRule{
		UserID:   userID,
		Pattern:  pattern,
		Category: category,
		Priority: priority,
		Enabled:  true,
	}
	if err := s.categories.CreateRule(ctx, rule); err != nil {
		return nil, err
	}

	logger.Info(ctx, "category rule added",
		zap.String("user_id", userID.String()),
		zap.String("pattern", pattern),
		zap.String("category", category),
	)

	if in.Backfill {
		if _, err := s.Rerun(ctx, userID); err != nil {
			logger.Error(ctx, "rule was created but backfilling it failed",
				zap.String("rule_id", rule.ID.String()),
				zap.Error(err),
			)
			return rule, err
		}
	}
	return rule, nil
}

func (s *categoryService) UpdateRule(
	ctx context.Context,
	userID, id uuid.UUID,
	in dto.UpdateRuleRequest,
) (*db.CategoryRule, error) {
	rule, err := s.categories.GetRule(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	fields := make([]string, 0, 4)
	if in.Pattern != nil {
		pattern := strings.ToLower(strings.TrimSpace(*in.Pattern))
		if pattern == "" {
			logger.Warn(ctx, "rule update carried an empty pattern", zap.String("rule_id", id.String()))
			return nil, errs.RulePatternEmpty
		}
		rule.Pattern = pattern
		fields = append(fields, "pattern")
	}
	if in.Category != nil {
		category := strings.ToLower(strings.TrimSpace(*in.Category))
		if category == "" {
			logger.Warn(ctx, "rule update carried an empty category", zap.String("rule_id", id.String()))
			return nil, errs.CategoryNameEmpty
		}
		rule.Category = category
		fields = append(fields, "category")
	}
	if in.Priority != nil {
		rule.Priority = *in.Priority
		fields = append(fields, "priority")
	}
	if in.Enabled != nil {
		rule.Enabled = *in.Enabled
		fields = append(fields, "enabled")
	}

	if len(fields) == 0 {
		logger.Warn(ctx, "rule update carried no changes", zap.String("rule_id", id.String()))
		return rule, nil
	}

	if err := s.categories.UpdateRule(ctx, rule, fields...); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *categoryService) DeleteRule(ctx context.Context, userID, id uuid.UUID) error {
	return s.categories.DeleteRule(ctx, userID, id)
}

func (s *categoryService) Rerun(ctx context.Context, userID uuid.UUID) (dto.ApplyRulesResponse, error) {
	report := dto.ApplyRulesResponse{}

	rules, err := s.categories.ListEnabledRules(ctx, userID)
	if err != nil {
		return report, err
	}
	if len(rules) == 0 {
		logger.Warn(ctx, "rule rerun found no enabled rules", zap.String("user_id", userID.String()))
		return report, nil
	}

	batch := s.cfg.Batch()
	offset := 0

	for {
		if err := ctx.Err(); err != nil {
			logger.Warn(ctx, "rule rerun stopped early",
				zap.String("user_id", userID.String()),
				zap.Error(err),
			)
			break
		}

		transactions, err := s.txns.ListForRules(ctx, userID, offset, batch)
		if err != nil {
			return report, err
		}
		if len(transactions) == 0 {
			break
		}

		pending := make(map[string][]uuid.UUID)
		for _, transaction := range transactions {
			report.Scanned++

			category := utils.MatchRule(ctx, rules, transaction.Counterparty, transaction.CounterVPA)
			if category == "" || category == transaction.Category {
				report.Skipped++
				continue
			}
			pending[category] = append(pending[category], transaction.ID)
		}

		for category, ids := range pending {
			if err := s.txns.UpdateCategories(ctx, userID, ids, category); err != nil {
				return report, err
			}
			report.Updated += len(ids)
		}

		offset += len(transactions)
		if len(transactions) < batch {
			break
		}
	}

	logger.Info(ctx, "rule rerun finished",
		zap.String("user_id", userID.String()),
		zap.Int("scanned", report.Scanned),
		zap.Int("updated", report.Updated),
		zap.Int("skipped", report.Skipped),
	)
	return report, nil
}

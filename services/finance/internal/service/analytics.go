package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"nimbus.ai/pkg/config"
	"nimbus.ai/pkg/logger"
	financeconfig "nimbus.ai/services/finance/internal/config"
	"nimbus.ai/services/finance/internal/model/dto"
	prepository "nimbus.ai/services/finance/internal/repository/postgres"
)

type AnalyticsService interface {
	Summary(ctx context.Context, userID uuid.UUID, from, to time.Time) (dto.SummaryResponse, error)
	Series(ctx context.Context, userID uuid.UUID, from, to time.Time, bucket dto.Bucket) ([]dto.SeriesPoint, error)
	Merchants(ctx context.Context, userID uuid.UUID, from, to time.Time, limit int) ([]dto.Group, error)
	Categories(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]dto.Group, error)
	Deltas(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]dto.CategoryDelta, error)
	Recurring(ctx context.Context, userID uuid.UUID) ([]dto.Recurring, error)
	Outliers(ctx context.Context, userID uuid.UUID, from, to time.Time, limit int) ([]dto.Outlier, error)
	Health(ctx context.Context, userID uuid.UUID) (dto.Health, error)
}

type analyticsService struct {
	clock    *config.TimeConfig
	rules    *financeconfig.RulesConfig
	txns     prepository.TransactionRepository
	messages prepository.MailMessageRepository
}

func NewAnalyticsService(
	clock *config.TimeConfig,
	rules *financeconfig.RulesConfig,
	txns prepository.TransactionRepository,
	messages prepository.MailMessageRepository,
) AnalyticsService {
	return &analyticsService{clock: clock, rules: rules, txns: txns, messages: messages}
}

func (s *analyticsService) Summary(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
) (dto.SummaryResponse, error) {
	current, err := s.txns.Summary(ctx, userID, from, to)
	if err != nil {
		return dto.SummaryResponse{}, err
	}

	window := to.Sub(from)
	previous, err := s.txns.Summary(ctx, userID, from.Add(-window), from)
	if err != nil {
		return dto.SummaryResponse{}, err
	}

	elapsed := int(to.Sub(from).Hours() / 24)
	total := daysInMonth(from)

	response := dto.SummaryResponse{
		OutMinor:     current.OutMinor,
		InMinor:      current.InMinor,
		NetMinor:     current.InMinor - current.OutMinor,
		Count:        current.Count,
		PrevOutMinor: previous.OutMinor,
		PrevInMinor:  previous.InMinor,
		DaysElapsed:  elapsed,
		DaysTotal:    total,
	}
	if elapsed > 0 {
		response.ProjectedOutMinor = current.OutMinor / int64(elapsed) * int64(total)
	} else {
		logger.Warn(ctx, "summary window has no elapsed days, cannot project the month",
			zap.String("user_id", userID.String()),
		)
	}
	if previous.OutMinor > 0 {
		response.OutDeltaBasis = int((current.OutMinor - previous.OutMinor) * 10000 / previous.OutMinor)
	}
	return response, nil
}

func (s *analyticsService) Series(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
	bucket dto.Bucket,
) ([]dto.SeriesPoint, error) {
	return s.txns.Series(ctx, userID, from, to, bucket, s.clock.Location().String())
}

func (s *analyticsService) Merchants(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
	limit int,
) ([]dto.Group, error) {
	return s.txns.Merchants(ctx, userID, from, to, limit)
}

func (s *analyticsService) Categories(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
) ([]dto.Group, error) {
	return s.txns.Categories(ctx, userID, from, to)
}

func (s *analyticsService) Deltas(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
) ([]dto.CategoryDelta, error) {
	window := to.Sub(from)
	return s.txns.CategoryDeltas(ctx, userID, from, to, from.Add(-window))
}

func (s *analyticsService) Recurring(ctx context.Context, userID uuid.UUID) ([]dto.Recurring, error) {
	since := time.Now().In(s.clock.Location()).AddDate(0, 0, -s.rules.RecurringDays())
	return s.txns.Recurring(ctx, userID, since, s.rules.RecurringCount())
}

func (s *analyticsService) Outliers(
	ctx context.Context,
	userID uuid.UUID,
	from, to time.Time,
	limit int,
) ([]dto.Outlier, error) {
	return s.txns.Outliers(ctx, userID, from, to, s.rules.OutlierBasis(), s.rules.RecurringCount(), limit)
}

func (s *analyticsService) Health(ctx context.Context, userID uuid.UUID) (dto.Health, error) {
	return s.messages.Health(ctx, userID)
}

func daysInMonth(at time.Time) int {
	return time.Date(at.Year(), at.Month()+1, 0, 0, 0, 0, 0, at.Location()).Day()
}

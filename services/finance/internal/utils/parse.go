package utils

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/enum"
)

var dateLayouts = []string{
	"02-01-06",
	"02-01-2006",
	"2 Jan, 2006",
	"2 January, 2006",
	"02-Jan-2006",
	"2-Jan-2006",
	"2006-01-02",
}

func AmountMinor(ctx context.Context, raw string) (int64, error) {
	cleaned := strings.NewReplacer(",", "", " ", "", " ", "").Replace(raw)
	if cleaned == "" {
		logger.Warn(ctx, "amount is empty")
		return 0, errs.ParserBadAmount
	}

	whole, frac, _ := strings.Cut(cleaned, ".")
	if whole == "" {
		whole = "0"
	}

	rupees, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		logger.Warn(ctx, "amount rupees not numeric", zap.String("raw", raw), zap.Error(err))
		return 0, errs.ParserBadAmount.Wrap(err)
	}

	if len(frac) > 2 {
		frac = frac[:2]
	}
	for len(frac) < 2 {
		frac += "0"
	}

	paise, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		logger.Warn(ctx, "amount paise not numeric", zap.String("raw", raw), zap.Error(err))
		return 0, errs.ParserBadAmount.Wrap(err)
	}

	return rupees*100 + paise, nil
}

func When(ctx context.Context, date, clock string, loc *time.Location, fallback time.Time) (time.Time, error) {
	date = strings.TrimSpace(date)
	clock = strings.TrimSpace(clock)

	var day time.Time
	var matched bool
	for _, layout := range dateLayouts {
		if v, err := time.ParseInLocation(layout, date, loc); err == nil {
			day = v
			matched = true
			break
		}
	}
	if !matched {
		logger.Warn(ctx, "date matched no known layout", zap.String("date", date))
		return time.Time{}, errs.ParserBadDate
	}

	if clock != "" {
		hhmmss, err := time.ParseInLocation("15:04:05", clock, loc)
		if err != nil {
			logger.Warn(ctx, "time matched no known layout", zap.String("time", clock), zap.Error(err))
			return time.Time{}, errs.ParserBadDate.Wrap(err)
		}
		return time.Date(day.Year(), day.Month(), day.Day(),
			hhmmss.Hour(), hhmmss.Minute(), hhmmss.Second(), 0, loc), nil
	}

	delivered := fallback.In(loc)
	if delivered.Year() == day.Year() && delivered.Month() == day.Month() && delivered.Day() == day.Day() {
		return delivered, nil
	}

	logger.Warn(ctx, "alert date differs from delivery date, using midnight",
		zap.String("date", date),
		zap.Time("delivered_at", delivered),
	)
	return day, nil
}

func DateRange(ctx context.Context, from, to string, loc *time.Location, defaultDays int) (time.Time, time.Time, error) {
	end := time.Now().In(loc)
	if to != "" {
		parsed, err := parseBoundary(to, loc)
		if err != nil {
			logger.Warn(ctx, "range end is not a valid date", zap.String("to", to), zap.Error(err))
			return time.Time{}, time.Time{}, errs.ParserBadDate.Wrap(err)
		}
		end = parsed.AddDate(0, 0, 1)
	}

	start := end.AddDate(0, 0, -defaultDays)
	if from != "" {
		parsed, err := parseBoundary(from, loc)
		if err != nil {
			logger.Warn(ctx, "range start is not a valid date", zap.String("from", from), zap.Error(err))
			return time.Time{}, time.Time{}, errs.ParserBadDate.Wrap(err)
		}
		start = parsed
	}

	if !start.Before(end) {
		logger.Warn(ctx, "range start is not before end",
			zap.Time("start", start),
			zap.Time("end", end),
		)
		return time.Time{}, time.Time{}, errs.ParserBadDate
	}
	return start, end, nil
}

func parseBoundary(value string, loc *time.Location) (time.Time, error) {
	if parsed, err := time.ParseInLocation("2006-01-02", value, loc); err == nil {
		return parsed, nil
	}
	return time.ParseInLocation(time.RFC3339, value, loc)
}

func Direction(ctx context.Context, raw string) (enum.Direction, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "credited":
		return enum.DirectionCredit, nil
	case "debited":
		return enum.DirectionDebit, nil
	default:
		logger.Warn(ctx, "alert direction is not recognised", zap.String("direction", raw))
		return "", errs.ParserBadDirection
	}
}

func FirstGroup(re *regexp.Regexp, text string) string {
	if m := re.FindStringSubmatch(text); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}

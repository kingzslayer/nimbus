package utils

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/model/db"
)

var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9]+`)

var seedCategories = []string{
	"food",
	"groceries",
	"travel",
	"shopping",
	"bills",
	"health",
	"entertainment",
	"investing",
	"transfers",
	"income",
}

var seedRules = []struct {
	Pattern  string
	Category string
	Priority int
}{
	{"swiggy", "food", 10},
	{"zomato", "food", 10},
	{"eatfit", "food", 20},
	{"dominos", "food", 20},
	{"blinkit", "groceries", 10},
	{"zepto", "groceries", 10},
	{"bigbasket", "groceries", 10},
	{"dmart", "groceries", 20},
	{"instamart", "groceries", 20},
	{"uber", "travel", 10},
	{"ola", "travel", 10},
	{"rapido", "travel", 10},
	{"irctc", "travel", 10},
	{"indigo", "travel", 20},
	{"makemytrip", "travel", 20},
	{"redbus", "travel", 20},
	{"amazon", "shopping", 10},
	{"flipkart", "shopping", 10},
	{"myntra", "shopping", 10},
	{"nykaa", "shopping", 20},
	{"ajio", "shopping", 20},
	{"airtel", "bills", 10},
	{"jio", "bills", 10},
	{"vodafone", "bills", 20},
	{"bescom", "bills", 10},
	{"tneb", "bills", 20},
	{"tata power", "bills", 20},
	{"act fibernet", "bills", 20},
	{"pharmeasy", "health", 10},
	{"apollo", "health", 20},
	{"cult", "health", 20},
	{"practo", "health", 20},
	{"netflix", "entertainment", 10},
	{"spotify", "entertainment", 10},
	{"hotstar", "entertainment", 10},
	{"bookmyshow", "entertainment", 20},
	{"prime video", "entertainment", 20},
	{"zerodha", "investing", 10},
	{"groww", "investing", 10},
	{"upstox", "investing", 20},
	{"coin", "investing", 30},
	{"salary", "income", 10},
}

func slug(raw string) string {
	return strings.Trim(nonAlphanumeric.ReplaceAllString(strings.ToLower(strings.TrimSpace(raw)), " "), " ")
}

func Fingerprint(direction string, amountMinor int64, counterparty, counterVPA string) string {
	who := slug(counterparty)
	if who == "" {
		who = slug(counterVPA)
	}
	if who == "" {
		return ""
	}
	return fmt.Sprintf("%s|%d|%s", direction, amountMinor, who)
}

func MatchRule(ctx context.Context, rules []db.CategoryRule, counterparty, counterVPA string) string {
	if len(rules) == 0 {
		return ""
	}

	haystack := strings.ToLower(counterparty + " " + counterVPA)
	if strings.TrimSpace(haystack) == "" {
		logger.Warn(ctx, "transaction has no counterparty or vpa to match a rule against")
		return ""
	}

	for _, rule := range rules {
		if rule.Pattern == "" {
			logger.Warn(ctx, "category rule has an empty pattern, skipping it",
				zap.String("rule_id", rule.ID.String()),
			)
			continue
		}
		if strings.Contains(haystack, rule.Pattern) {
			return rule.Category
		}
	}
	return ""
}

func SeedCategories(userID uuid.UUID) []db.Category {
	categories := make([]db.Category, 0, len(seedCategories))
	for slot, name := range seedCategories {
		categories = append(categories, db.Category{
			UserID: userID,
			Name:   name,
			Slot:   slot,
			Seeded: true,
		})
	}
	return categories
}

func SeedRules(userID uuid.UUID) []db.CategoryRule {
	rules := make([]db.CategoryRule, 0, len(seedRules))
	for _, seed := range seedRules {
		rules = append(rules, db.CategoryRule{
			UserID:   userID,
			Pattern:  seed.Pattern,
			Category: seed.Category,
			Priority: seed.Priority,
			Enabled:  true,
			Seeded:   true,
		})
	}
	return rules
}

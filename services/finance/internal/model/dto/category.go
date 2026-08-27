package dto

type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
	Slot int    `json:"slot"`
}

type UpdateCategoryRequest struct {
	Name *string `json:"name"`
	Slot *int    `json:"slot"`
}

type CreateRuleRequest struct {
	Pattern  string `json:"pattern" binding:"required"`
	Category string `json:"category" binding:"required"`
	Priority int    `json:"priority"`
	Backfill bool   `json:"backfill"`
}

type UpdateRuleRequest struct {
	Pattern  *string `json:"pattern"`
	Category *string `json:"category"`
	Priority *int    `json:"priority"`
	Enabled  *bool   `json:"enabled"`
}

type CategoryResponse struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Slot   int    `json:"slot"`
	Seeded bool   `json:"seeded"`
}

type RuleResponse struct {
	ID       string `json:"id"`
	Pattern  string `json:"pattern"`
	Category string `json:"category"`
	Priority int    `json:"priority"`
	Enabled  bool   `json:"enabled"`
	Seeded   bool   `json:"seeded"`
	Matches  int    `json:"matches"`
}

type ApplyRulesResponse struct {
	Scanned int `json:"scanned"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
}

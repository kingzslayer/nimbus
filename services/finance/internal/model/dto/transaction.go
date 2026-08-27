package dto

type UpdateTransactionRequest struct {
	Counterparty *string `json:"counterparty"`
	Category     *string `json:"category"`
	AmountMinor  *int64  `json:"amount_minor"`
	NeedsReview  *bool   `json:"needs_review"`
}

type TransactionResponse struct {
	ID           string `json:"id"`
	Direction    string `json:"direction"`
	AmountMinor  int64  `json:"amount_minor"`
	Currency     string `json:"currency"`
	OccurredAt   string `json:"occurred_at"`
	Counterparty string `json:"counterparty"`
	CounterVPA   string `json:"counter_vpa,omitempty"`
	AccountHint  string `json:"account_hint,omitempty"`
	Method       string `json:"method"`
	ReferenceNo  string `json:"reference_no,omitempty"`
	Category     string `json:"category,omitempty"`

	CategorySource string `json:"category_source"`
	DedupeStatus   string `json:"dedupe_status"`
	DuplicateOf    string `json:"duplicate_of,omitempty"`
	NeedsReview    bool   `json:"needs_review"`
}

type MarkDuplicateRequest struct {
	Duplicate   bool   `json:"duplicate"`
	DuplicateOf string `json:"duplicate_of"`
}

type DuplicateImpactResponse struct {
	OutMinor int64 `json:"out_minor"`
	InMinor  int64 `json:"in_minor"`
	Count    int   `json:"count"`
}

type SummaryResponse struct {
	OutMinor      int64 `json:"out_minor"`
	InMinor       int64 `json:"in_minor"`
	NetMinor      int64 `json:"net_minor"`
	Count         int   `json:"count"`
	PrevOutMinor  int64 `json:"prev_out_minor"`
	PrevInMinor   int64 `json:"prev_in_minor"`
	OutDeltaBasis int   `json:"out_delta_basis"`

	ProjectedOutMinor int64 `json:"projected_out_minor"`
	DaysElapsed       int   `json:"days_elapsed"`
	DaysTotal         int   `json:"days_total"`
}

type CategoryDeltaResponse struct {
	Label         string `json:"label"`
	CurrentMinor  int64  `json:"current_minor"`
	PreviousMinor int64  `json:"previous_minor"`
	DeltaMinor    int64  `json:"delta_minor"`
	Count         int    `json:"count"`
}

type RecurringResponse struct {
	Label        string `json:"label"`
	AmountMinor  int64  `json:"amount_minor"`
	Count        int    `json:"count"`
	LastAt       string `json:"last_at"`
	NextAt       string `json:"next_at"`
	YearlyMinor  int64  `json:"yearly_minor"`
	IntervalDays int    `json:"interval_days"`
}

type OutlierResponse struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	AmountMinor  int64  `json:"amount_minor"`
	TypicalMinor int64  `json:"typical_minor"`
	OccurredAt   string `json:"occurred_at"`
}

type HealthResponse struct {
	Parsed    int    `json:"parsed"`
	Unmatched int    `json:"unmatched"`
	Failed    int    `json:"failed"`
	Pending   int    `json:"pending"`
	Total     int    `json:"total"`
	LastAt    string `json:"last_at,omitempty"`
	QuietDays int    `json:"quiet_days"`
}

type SeriesPointResponse struct {
	Bucket   string `json:"bucket"`
	OutMinor int64  `json:"out_minor"`
	InMinor  int64  `json:"in_minor"`
	Count    int    `json:"count"`
}

type GroupResponse struct {
	Label      string `json:"label"`
	TotalMinor int64  `json:"total_minor"`
	Count      int    `json:"count"`
}

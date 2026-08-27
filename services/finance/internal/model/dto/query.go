package dto

import (
	"time"

	"nimbus.ai/services/finance/internal/model/enum"
)

type Bucket string

const (
	BucketDay   Bucket = "day"
	BucketWeek  Bucket = "week"
	BucketMonth Bucket = "month"
)

type TransactionFilter struct {
	From        *time.Time
	To          *time.Time
	Direction   enum.Direction
	Method      enum.Method
	Category    string
	Search      string
	NeedsReview *bool

	DedupeStatus      enum.DedupeStatus
	IncludeDuplicates bool
	Uncategorised     bool
}

type Summary struct {
	OutMinor int64
	InMinor  int64
	Count    int
}

type SeriesPoint struct {
	Bucket   time.Time
	OutMinor int64
	InMinor  int64
	Count    int
}

type Group struct {
	Label      string
	TotalMinor int64
	Count      int
}

type CategoryDelta struct {
	Label         string
	CurrentMinor  int64
	PreviousMinor int64
	Count         int
}

type Recurring struct {
	Label        string
	AmountMinor  int64
	Count        int
	LastAt       time.Time
	IntervalDays float64
}

type Outlier struct {
	ID           string
	Label        string
	AmountMinor  int64
	TypicalMinor int64
	OccurredAt   time.Time
}

type Health struct {
	Parsed    int
	Unmatched int
	Failed    int
	Pending   int
	LastAt    *time.Time
}

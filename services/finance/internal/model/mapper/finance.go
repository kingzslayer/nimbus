package mapper

import (
	"time"

	"nimbus.ai/services/finance/internal/model/db"
	"nimbus.ai/services/finance/internal/model/dto"
)

func ToAccountResponse(a *db.MailAccount) dto.AccountResponse {
	if a == nil {
		return dto.AccountResponse{}
	}
	response := dto.AccountResponse{
		ID:     a.ID.String(),
		Email:  a.Email,
		Status: string(a.Status),
	}
	if a.LastSyncedAt != nil {
		response.LastSyncedAt = a.LastSyncedAt.Format(time.RFC3339)
	}
	return response
}

func ToSenderResponse(s db.MailSender) dto.SenderResponse {
	return dto.SenderResponse{
		ID:        s.ID.String(),
		Address:   s.Address,
		Label:     s.Label,
		ParserKey: s.ParserKey,
		Enabled:   s.Enabled,
	}
}

func ToSenderResponses(senders []db.MailSender) []dto.SenderResponse {
	responses := make([]dto.SenderResponse, 0, len(senders))
	for _, sender := range senders {
		responses = append(responses, ToSenderResponse(sender))
	}
	return responses
}

func ToTransactionResponse(t db.Transaction) dto.TransactionResponse {
	response := dto.TransactionResponse{
		ID:           t.ID.String(),
		Direction:    string(t.Direction),
		AmountMinor:  t.AmountMinor,
		Currency:     t.Currency,
		OccurredAt:   t.OccurredAt.Format(time.RFC3339),
		Counterparty: t.Counterparty,
		CounterVPA:   t.CounterVPA,
		AccountHint:  t.AccountHint,
		Method:       string(t.Method),
		ReferenceNo:  t.ReferenceNo,
		Category:     t.Category,

		CategorySource: string(t.CategorySource),
		DedupeStatus:   string(t.DedupeStatus),
		NeedsReview:    t.NeedsReview,
	}
	if t.DuplicateOf != nil {
		response.DuplicateOf = t.DuplicateOf.String()
	}
	return response
}

func ToTransactionResponses(transactions []db.Transaction) []dto.TransactionResponse {
	responses := make([]dto.TransactionResponse, 0, len(transactions))
	for _, transaction := range transactions {
		responses = append(responses, ToTransactionResponse(transaction))
	}
	return responses
}

func ToSyncRunResponse(r *db.SyncRun) dto.SyncRunResponse {
	if r == nil {
		return dto.SyncRunResponse{}
	}
	response := dto.SyncRunResponse{
		ID:                  r.ID.String(),
		Kind:                string(r.Kind),
		Status:              string(r.Status),
		QueuedAt:            r.QueuedAt.Format(time.RFC3339),
		MessagesSeen:        r.MessagesSeen,
		MessagesStored:      r.MessagesStored,
		MessagesFailed:      r.MessagesFailed,
		TransactionsCreated: r.TransactionsCreated,
		Unmatched:           r.Unmatched,
		Error:               r.Error,
	}
	if r.StartedAt != nil {
		response.StartedAt = r.StartedAt.Format(time.RFC3339)
	}
	if r.FinishedAt != nil {
		response.FinishedAt = r.FinishedAt.Format(time.RFC3339)
	}
	return response
}

func ToSyncRunResponses(runs []db.SyncRun) []dto.SyncRunResponse {
	responses := make([]dto.SyncRunResponse, 0, len(runs))
	for i := range runs {
		responses = append(responses, ToSyncRunResponse(&runs[i]))
	}
	return responses
}

func ToMessageResponses(messages []db.MailMessage) []dto.MessageResponse {
	responses := make([]dto.MessageResponse, 0, len(messages))
	for _, message := range messages {
		responses = append(responses, dto.MessageResponse{
			ID:           message.ID.String(),
			Subject:      message.Subject,
			Snippet:      message.Snippet,
			FromAddress:  message.FromAddress,
			InternalDate: message.InternalDate.Format(time.RFC3339),
			ParseStatus:  string(message.ParseStatus),
			ParseError:   message.ParseError,
		})
	}
	return responses
}

func ToSeriesResponses(points []dto.SeriesPoint) []dto.SeriesPointResponse {
	responses := make([]dto.SeriesPointResponse, 0, len(points))
	for _, point := range points {
		responses = append(responses, dto.SeriesPointResponse{
			Bucket:   point.Bucket.Format(time.RFC3339),
			OutMinor: point.OutMinor,
			InMinor:  point.InMinor,
			Count:    point.Count,
		})
	}
	return responses
}

func ToGroupResponses(groups []dto.Group) []dto.GroupResponse {
	responses := make([]dto.GroupResponse, 0, len(groups))
	for _, group := range groups {
		responses = append(responses, dto.GroupResponse{
			Label:      group.Label,
			TotalMinor: group.TotalMinor,
			Count:      group.Count,
		})
	}
	return responses
}

func ToCategoryResponse(c db.Category) dto.CategoryResponse {
	return dto.CategoryResponse{
		ID:     c.ID.String(),
		Name:   c.Name,
		Slot:   c.Slot,
		Seeded: c.Seeded,
	}
}

func ToCategoryResponses(categories []db.Category) []dto.CategoryResponse {
	responses := make([]dto.CategoryResponse, 0, len(categories))
	for _, category := range categories {
		responses = append(responses, ToCategoryResponse(category))
	}
	return responses
}

func ToRuleResponse(r db.CategoryRule, matches int) dto.RuleResponse {
	return dto.RuleResponse{
		ID:       r.ID.String(),
		Pattern:  r.Pattern,
		Category: r.Category,
		Priority: r.Priority,
		Enabled:  r.Enabled,
		Seeded:   r.Seeded,
		Matches:  matches,
	}
}

func ToRuleResponses(rules []db.CategoryRule, matches []int) []dto.RuleResponse {
	responses := make([]dto.RuleResponse, 0, len(rules))
	for i, rule := range rules {
		count := 0
		if i < len(matches) {
			count = matches[i]
		}
		responses = append(responses, ToRuleResponse(rule, count))
	}
	return responses
}

func ToDeltaResponses(deltas []dto.CategoryDelta) []dto.CategoryDeltaResponse {
	responses := make([]dto.CategoryDeltaResponse, 0, len(deltas))
	for _, delta := range deltas {
		responses = append(responses, dto.CategoryDeltaResponse{
			Label:         delta.Label,
			CurrentMinor:  delta.CurrentMinor,
			PreviousMinor: delta.PreviousMinor,
			DeltaMinor:    delta.CurrentMinor - delta.PreviousMinor,
			Count:         delta.Count,
		})
	}
	return responses
}

func ToRecurringResponses(recurring []dto.Recurring) []dto.RecurringResponse {
	responses := make([]dto.RecurringResponse, 0, len(recurring))
	for _, item := range recurring {
		interval := int(item.IntervalDays + 0.5)
		if interval <= 0 {
			interval = 30
		}
		responses = append(responses, dto.RecurringResponse{
			Label:        item.Label,
			AmountMinor:  item.AmountMinor,
			Count:        item.Count,
			LastAt:       item.LastAt.Format(time.RFC3339),
			NextAt:       item.LastAt.AddDate(0, 0, interval).Format(time.RFC3339),
			YearlyMinor:  item.AmountMinor * int64(365/interval),
			IntervalDays: interval,
		})
	}
	return responses
}

func ToOutlierResponses(outliers []dto.Outlier) []dto.OutlierResponse {
	responses := make([]dto.OutlierResponse, 0, len(outliers))
	for _, outlier := range outliers {
		responses = append(responses, dto.OutlierResponse{
			ID:           outlier.ID,
			Label:        outlier.Label,
			AmountMinor:  outlier.AmountMinor,
			TypicalMinor: outlier.TypicalMinor,
			OccurredAt:   outlier.OccurredAt.Format(time.RFC3339),
		})
	}
	return responses
}

func ToHealthResponse(health dto.Health, now time.Time) dto.HealthResponse {
	response := dto.HealthResponse{
		Parsed:    health.Parsed,
		Unmatched: health.Unmatched,
		Failed:    health.Failed,
		Pending:   health.Pending,
		Total:     health.Parsed + health.Unmatched + health.Failed + health.Pending,
	}
	if health.LastAt != nil {
		response.LastAt = health.LastAt.Format(time.RFC3339)
		response.QuietDays = int(now.Sub(*health.LastAt).Hours() / 24)
	}
	return response
}

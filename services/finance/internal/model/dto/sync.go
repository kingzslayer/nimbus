package dto

type StartSyncRequest struct {
	Kind string `json:"kind" binding:"required,oneof=backfill incremental manual"`
	From string `json:"from"`
	To   string `json:"to"`
}

type SyncRunResponse struct {
	ID                  string `json:"id"`
	Kind                string `json:"kind"`
	Status              string `json:"status"`
	QueuedAt            string `json:"queued_at"`
	StartedAt           string `json:"started_at,omitempty"`
	FinishedAt          string `json:"finished_at,omitempty"`
	MessagesSeen        int    `json:"messages_seen"`
	MessagesStored      int    `json:"messages_stored"`
	MessagesFailed      int    `json:"messages_failed"`
	TransactionsCreated int    `json:"transactions_created"`
	Unmatched           int    `json:"unmatched"`
	Error               string `json:"error,omitempty"`
}

type ReplayResponse struct {
	Recovered int `json:"recovered"`
}

type MessageResponse struct {
	ID           string `json:"id"`
	Subject      string `json:"subject"`
	Snippet      string `json:"snippet"`
	FromAddress  string `json:"from_address"`
	InternalDate string `json:"internal_date"`
	ParseStatus  string `json:"parse_status"`
	ParseError   string `json:"parse_error,omitempty"`
}

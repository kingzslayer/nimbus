package dto

import "time"

type MailProfile struct {
	Email     string
	HistoryID uint64
}

type MailPage struct {
	MessageIDs    []string
	NextPageToken string
	HistoryID     uint64
}

type MailMessage struct {
	GmailMessageID string
	ThreadID       string
	From           string
	Subject        string
	Snippet        string
	Body           string
	InternalDate   time.Time
}

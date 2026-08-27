package dto

type ConnectResponse struct {
	URL string `json:"url"`
}

type AccountResponse struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	Status       string `json:"status"`
	LastSyncedAt string `json:"last_synced_at,omitempty"`
}

package dto

type CreateSenderRequest struct {
	Address   string `json:"address" binding:"required"`
	Label     string `json:"label"`
	ParserKey string `json:"parser_key" binding:"required"`
}

type UpdateSenderRequest struct {
	Label     *string `json:"label"`
	ParserKey *string `json:"parser_key"`
	Enabled   *bool   `json:"enabled"`
}

type ParsersResponse struct {
	Keys []string `json:"keys"`
}

type SenderResponse struct {
	ID        string `json:"id"`
	Address   string `json:"address"`
	Label     string `json:"label"`
	ParserKey string `json:"parser_key"`
	Enabled   bool   `json:"enabled"`
}

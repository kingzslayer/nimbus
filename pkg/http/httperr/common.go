package httperr

import "net/http"

var (
	MethodNotAllowed = New("Method not allowed", http.StatusMethodNotAllowed)
	BadRequest       = New("Invalid request", http.StatusBadRequest)
	Unauthorized     = New("Unauthorized", http.StatusUnauthorized)
	Forbidden        = New("Forbidden", http.StatusForbidden)
	NotFound         = New("Not found", http.StatusNotFound)
)

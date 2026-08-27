package errs

import (
	"net/http"

	"nimbus.ai/pkg/http/httperr"
)

var (
	UserNotFound  = httperr.New("User not found", http.StatusNotFound)
	UserSuspended = httperr.New("Account is suspended", http.StatusForbidden)
	UserDisabled  = httperr.New("Account is disabled", http.StatusForbidden)

	GoogleSignInFailed   = httperr.New("Google sign-in failed", http.StatusBadGateway)
	GoogleIdTokenInvalid = httperr.New("Google sign-in failed", http.StatusBadGateway)

	OTPInvalid         = httperr.New("Invalid verification code", http.StatusUnauthorized)
	OTPExpired         = httperr.New("Verification code has expired", http.StatusUnauthorized)
	OTPTooManyAttempts = httperr.New("Too many failed attempts. Request a new code", http.StatusTooManyRequests)
	OTPCooldown        = httperr.New("Please wait before requesting another code", http.StatusTooManyRequests)
	OTPSendFailed      = httperr.New("Unable to send verification code", http.StatusBadGateway)
)

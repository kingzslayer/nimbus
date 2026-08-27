package errs

import (
	"net/http"

	"nimbus.ai/pkg/http/httperr"
)

var (
	AccountNotFound     = httperr.New("No mailbox connected", http.StatusNotFound)
	AccountDisconnected = httperr.New("Mailbox is disconnected", http.StatusConflict)
	TokenExpired        = httperr.New("Gmail access expired, reconnect your mailbox", http.StatusUnauthorized)

	GoogleConnectFailed = httperr.New("Could not connect your mailbox", http.StatusBadGateway)
	GoogleStateInvalid  = httperr.New("Could not connect your mailbox", http.StatusBadRequest)
	GmailFetchFailed    = httperr.New("Could not read your mailbox", http.StatusBadGateway)

	SenderNotFound  = httperr.New("Sender rule not found", http.StatusNotFound)
	SenderDuplicate = httperr.New("That sender is already being watched", http.StatusConflict)

	ParserKeyUnknown     = httperr.New("That parser is not one we support", http.StatusBadRequest)
	SenderAddressInvalid = httperr.New("Enter an email address or a domain", http.StatusBadRequest)

	MessageNotFound = httperr.New("Message not found", http.StatusNotFound)

	ParserNoMatch      = httperr.New("No rule matched this alert", http.StatusUnprocessableEntity)
	ParserIgnored      = httperr.New("This alert is not a transaction", http.StatusUnprocessableEntity)
	ParserBadAmount    = httperr.New("Could not read the amount in this alert", http.StatusUnprocessableEntity)
	ParserBadDate      = httperr.New("Could not read the date in this alert", http.StatusUnprocessableEntity)
	ParserBadDirection = httperr.New("Could not tell if this alert was money in or out", http.StatusUnprocessableEntity)

	TransactionNotFound = httperr.New("Transaction not found", http.StatusNotFound)
	TransactionSelfDupe = httperr.New("A transaction cannot duplicate itself", http.StatusBadRequest)
	DuplicateNotFound   = httperr.New("The transaction you marked it against was not found", http.StatusNotFound)

	CategoryNotFound  = httperr.New("Category not found", http.StatusNotFound)
	CategoryDuplicate = httperr.New("You already have a category with that name", http.StatusConflict)
	CategoryNameEmpty = httperr.New("Give the category a name", http.StatusBadRequest)
	CategorySeeded    = httperr.New("Seeded categories cannot be renamed", http.StatusConflict)

	RuleNotFound     = httperr.New("Rule not found", http.StatusNotFound)
	RuleDuplicate    = httperr.New("A rule with that pattern already exists", http.StatusConflict)
	RulePatternEmpty = httperr.New("Give the rule something to match on", http.StatusBadRequest)

	SyncNotFound       = httperr.New("Sync run not found", http.StatusNotFound)
	SyncAlreadyRunning = httperr.New("A sync is already running", http.StatusConflict)
)

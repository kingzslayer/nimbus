package enum

type AccountStatus string

const (
	AccountConnected    AccountStatus = "connected"
	AccountExpired      AccountStatus = "expired"
	AccountDisconnected AccountStatus = "disconnected"
)

type ParseStatus string

const (
	ParsePending   ParseStatus = "pending"
	ParseParsed    ParseStatus = "parsed"
	ParseUnmatched ParseStatus = "unmatched"
	ParseFailed    ParseStatus = "failed"
	ParseIgnored   ParseStatus = "ignored"
)

type Direction string

const (
	DirectionDebit  Direction = "debit"
	DirectionCredit Direction = "credit"
)

type Method string

const (
	MethodUPI        Method = "upi"
	MethodCreditCard Method = "credit_card"
	MethodDebitCard  Method = "debit_card"
	MethodNetBanking Method = "netbanking"
	MethodNACH       Method = "nach"
	MethodOther      Method = "other"
)

type SyncKind string

const (
	SyncBackfill    SyncKind = "backfill"
	SyncIncremental SyncKind = "incremental"
	SyncManual      SyncKind = "manual"
)

type SyncStatus string

const (
	SyncQueued    SyncStatus = "queued"
	SyncRunning   SyncStatus = "running"
	SyncCompleted SyncStatus = "completed"
	SyncFailed    SyncStatus = "failed"
)

type CategorySource string

const (
	CategoryNone   CategorySource = "none"
	CategoryAuto   CategorySource = "auto"
	CategoryManual CategorySource = "manual"
)

type DedupeStatus string

const (
	DedupeUnique    DedupeStatus = "unique"
	DedupeOpen      DedupeStatus = "open"
	DedupeConfirmed DedupeStatus = "confirmed"
	DedupeDismissed DedupeStatus = "dismissed"
)

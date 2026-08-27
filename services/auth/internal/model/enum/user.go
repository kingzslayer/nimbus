package enum

type UserStatus string

const (
	UserActive    UserStatus = "active"
	UserSuspended UserStatus = "suspended"
	UserDisabled  UserStatus = "disabled"
)

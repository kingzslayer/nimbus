package db

import (
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/services/auth/internal/model/enum"
	"nimbus.ai/services/auth/internal/utils"
)

type User struct {
	ID     uuid.UUID       `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	Email  string          `gorm:"column:email;type:text;uniqueIndex;not null"`
	Name   string          `gorm:"column:name;type:text;not null;default:''"`
	Status enum.UserStatus `gorm:"column:status;type:text;not null;default:active;check:status IN ('active','suspended','disabled')"`
	orm.BaseAudit
}

func (User) TableName() string { return "users" }

func (u *User) BeforeSave(tx *gorm.DB) error {
	u.Name = strings.TrimSpace(u.Name)
	u.Email = utils.Normalize(u.Email)
	return nil
}

func (u User) AuditFields() map[string]any {
	return map[string]any{
		"name":   u.Name,
		"email":  u.Email,
		"status": string(u.Status),
	}
}

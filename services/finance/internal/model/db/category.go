package db

import (
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"nimbus.ai/pkg/orm"
)

type Category struct {
	ID     uuid.UUID `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	UserID uuid.UUID `gorm:"column:user_id;type:uuid;not null;uniqueIndex:ux_categories_user_name"`
	Name   string    `gorm:"column:name;type:text;not null;uniqueIndex:ux_categories_user_name"`
	Slot   int       `gorm:"column:slot;not null;default:0"`
	Seeded bool      `gorm:"column:seeded;not null;default:false"`
	orm.FullAudit
}

func (Category) TableName() string { return "categories" }

func (c *Category) BeforeSave(tx *gorm.DB) error {
	c.Name = strings.ToLower(strings.TrimSpace(c.Name))
	return nil
}

func (c Category) AuditFields() map[string]any {
	return map[string]any{"name": c.Name, "slot": c.Slot}
}

package db

import (
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"nimbus.ai/pkg/orm"
)

type CategoryRule struct {
	ID       uuid.UUID `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	UserID   uuid.UUID `gorm:"column:user_id;type:uuid;not null;index:ix_category_rules_user_priority,priority:1;uniqueIndex:ux_category_rules_user_pattern,priority:1"`
	Pattern  string    `gorm:"column:pattern;type:text;not null;uniqueIndex:ux_category_rules_user_pattern,priority:2"`
	Category string    `gorm:"column:category;type:text;not null"`
	Priority int       `gorm:"column:priority;not null;default:100;index:ix_category_rules_user_priority,priority:2"`
	Enabled  bool      `gorm:"column:enabled;not null;default:true"`
	Seeded   bool      `gorm:"column:seeded;not null;default:false"`
	orm.FullAudit
}

func (CategoryRule) TableName() string { return "category_rules" }

func (r *CategoryRule) BeforeSave(tx *gorm.DB) error {
	r.Pattern = strings.ToLower(strings.TrimSpace(r.Pattern))
	r.Category = strings.ToLower(strings.TrimSpace(r.Category))
	return nil
}

func (r CategoryRule) AuditFields() map[string]any {
	return map[string]any{"pattern": r.Pattern, "category": r.Category, "enabled": r.Enabled}
}

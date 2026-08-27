package orm

import (
	"reflect"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"nimbus.ai/pkg/scope"
)

const (
	createdByField = "CreatedBy"
	updatedByField = "UpdatedBy"
)

type BaseAudit struct {
	CreatedAt time.Time      `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"column:updated_at;not null;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

type FullAudit struct {
	BaseAudit
	CreatedBy *uuid.UUID `gorm:"column:created_by;type:uuid"`
	UpdatedBy *uuid.UUID `gorm:"column:updated_by;type:uuid"`
}

func RegisterAuditCallbacks(db *gorm.DB) error {
	if err := db.Callback().Create().Before("gorm:create").Register("audit:set_created_by", setCreatedBy); err != nil {
		return err
	}
	if err := db.Callback().Update().Before("gorm:update").Register("audit:set_updated_by", setUpdatedBy); err != nil {
		return err
	}
	return nil
}

func setCreatedBy(db *gorm.DB) {
	actor, ok := scope.User(db.Statement.Context)
	if !ok {
		return
	}
	setAuditField(db, createdByField, actor, false)
	setAuditField(db, updatedByField, actor, false)
}

func setUpdatedBy(db *gorm.DB) {
	actor, ok := scope.User(db.Statement.Context)
	if !ok {
		return
	}
	setAuditField(db, updatedByField, actor, true)
}

func setAuditField(db *gorm.DB, fieldName string, actor uuid.UUID, overwrite bool) {
	if db.Statement.Schema == nil {
		return
	}
	field := db.Statement.Schema.LookUpField(fieldName)
	if field == nil {
		return
	}
	ctx := db.Statement.Context
	switch db.Statement.ReflectValue.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < db.Statement.ReflectValue.Len(); i++ {
			rv := db.Statement.ReflectValue.Index(i)
			if _, isZero := field.ValueOf(ctx, rv); overwrite || isZero {
				_ = field.Set(ctx, rv, actor)
			}
		}
	case reflect.Struct:
		if _, isZero := field.ValueOf(ctx, db.Statement.ReflectValue); overwrite || isZero {
			_ = field.Set(ctx, db.Statement.ReflectValue, actor)
		}
	}
}

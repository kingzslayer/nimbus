package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"nimbus.ai/pkg/orm"
)

const postgresPingTimeout = 5 * time.Second

func NewClient(c *PostgresConfig) (*gorm.DB, error) {
	gdb, err := gorm.Open(postgres.Open(c.DSN()), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, fmt.Errorf("access sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(c.MaxOpen())
	sqlDB.SetMaxIdleConns(c.MaxIdle())
	sqlDB.SetConnMaxLifetime(time.Duration(c.ConnMaxLifetimeMinutes()) * time.Minute)

	if err := orm.RegisterAuditCallbacks(gdb); err != nil {
		return nil, fmt.Errorf("register audit callbacks: %w", err)
	}

	if err := pingPostgres(sqlDB); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return gdb, nil
}

func pingPostgres(db *sql.DB) error {
	ctx, cancel := context.WithTimeout(context.Background(), postgresPingTimeout)
	defer cancel()
	return db.PingContext(ctx)
}

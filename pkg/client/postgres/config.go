package postgres

import (
	"fmt"

	"github.com/knadh/koanf/v2"
)

type PostgresConfig struct{ k *koanf.Koanf }

func NewPostgresConfig(k *koanf.Koanf) *PostgresConfig { return &PostgresConfig{k} }

func (c *PostgresConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.k.String("postgres.db.host"), c.k.Int("postgres.db.port"),
		c.k.String("postgres.db.user"), c.k.String("postgres.db.password"),
		c.k.String("postgres.db.name"), c.k.String("postgres.db.ssl.mode"))
}

func (c *PostgresConfig) MaxOpen() int {
	if v := c.k.Int("postgres.db.pool.max.open"); v > 0 {
		return v
	}
	return 25
}

func (c *PostgresConfig) MaxIdle() int {
	if v := c.k.Int("postgres.db.pool.max.idle"); v > 0 {
		return v
	}
	return 5
}

func (c *PostgresConfig) ConnMaxLifetimeMinutes() int {
	if v := c.k.Int("postgres.db.pool.conn.max.lifetime"); v > 0 {
		return v
	}
	return 30
}

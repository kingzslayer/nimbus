package config

import (
	"time"

	"github.com/knadh/koanf/v2"
)

const (
	SyncLockKey             = "finance:sync:lock"
	SeedSenderAddress       = "hdfcbank.bank.in"
	SeedSenderLabel         = "HDFC Bank"
	SeedSenderParserKey     = "hdfc"
	defaultIntervalSeconds  = 900
	defaultBackfillDays     = 90
	defaultPageSize         = 100
	defaultFetchConcurrency = 5
	defaultLookbackDays     = 7
	defaultMaxPages         = 50
	defaultClaimSeconds     = 5
	defaultClaimBatch       = 3
	defaultReplayBatch      = 200
	defaultStaleMinutes     = 30
	quotaUnitsPerUserPerSec = 250
	quotaUnitsPerMessageGet = 20
)

type SyncConfig struct{ k *koanf.Koanf }

func NewSyncConfig(k *koanf.Koanf) *SyncConfig { return &SyncConfig{k} }

func (c *SyncConfig) Interval() time.Duration {
	v := c.k.Int("sync.interval.seconds")
	if v <= 0 {
		v = defaultIntervalSeconds
	}
	return time.Duration(v) * time.Second
}

func (c *SyncConfig) BackfillDays() int {
	if v := c.k.Int("sync.backfill.days"); v > 0 {
		return v
	}
	return defaultBackfillDays
}

func (c *SyncConfig) PageSize() int64 {
	if v := c.k.Int64("sync.page.size"); v > 0 {
		return v
	}
	return defaultPageSize
}

func (c *SyncConfig) FetchConcurrency() int {
	if v := c.k.Int("sync.fetch.concurrency"); v > 0 {
		return v
	}
	return defaultFetchConcurrency
}

func (c *SyncConfig) LookbackDays() int {
	if v := c.k.Int("sync.lookback.days"); v > 0 {
		return v
	}
	return defaultLookbackDays
}

func (c *SyncConfig) MaxPages() int {
	if v := c.k.Int("sync.max.pages"); v > 0 {
		return v
	}
	return defaultMaxPages
}

func (c *SyncConfig) SchedulerEnabled() bool { return c.k.Bool("sync.scheduler.enabled") }

func (c *SyncConfig) ClaimInterval() time.Duration {
	v := c.k.Int("sync.claim.seconds")
	if v <= 0 {
		v = defaultClaimSeconds
	}
	return time.Duration(v) * time.Second
}

func (c *SyncConfig) ClaimBatch() int {
	if v := c.k.Int("sync.claim.batch"); v > 0 {
		return v
	}
	return defaultClaimBatch
}

func (c *SyncConfig) ReplayBatch() int {
	if v := c.k.Int("sync.replay.batch"); v > 0 {
		return v
	}
	return defaultReplayBatch
}

func (c *SyncConfig) StaleAfter() time.Duration {
	v := c.k.Int("sync.stale.minutes")
	if v <= 0 {
		v = defaultStaleMinutes
	}
	return time.Duration(v) * time.Minute
}

func (c *SyncConfig) FetchInterval() time.Duration {
	return time.Second / time.Duration(quotaUnitsPerUserPerSec/quotaUnitsPerMessageGet)
}

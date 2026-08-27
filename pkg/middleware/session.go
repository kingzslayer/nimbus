package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	gredis "nimbus.ai/pkg/client/redis"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/http/httpx"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/scope"
)

var (
	ErrSessionInvalid = httperr.New("Invalid session", http.StatusUnauthorized)
	ErrSessionExpired = httperr.New("Session expired, sign in again", http.StatusUnauthorized)
)

type SessionOptions struct {
	KeyPrefix      string
	SlidingSeconds int
	CapSeconds     int
}

type SessionRecord struct {
	UserID    string `json:"user_id"`
	CreatedAt int64  `json:"created_at"`
}

func Session(rdb *gredis.Client, o SessionOptions) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := httpx.BearerToken(c)
		if token == "" {
			httpx.Error(c, ErrSessionInvalid)
			return
		}

		ctx := c.Request.Context()
		key := o.KeyPrefix + token

		raw, err := rdb.Get(ctx, key).Result()
		if errors.Is(err, goredis.Nil) {
			httpx.Error(c, ErrSessionExpired)
			return
		}
		if err != nil {
			httpx.Error(c, httperr.From(err))
			return
		}

		var rec SessionRecord
		if err := json.Unmarshal([]byte(raw), &rec); err != nil {
			httpx.Error(c, ErrSessionInvalid.Wrap(err))
			return
		}
		uid, err := uuid.Parse(rec.UserID)
		if err != nil {
			httpx.Error(c, ErrSessionInvalid.Wrap(err))
			return
		}

		age := time.Now().Unix() - rec.CreatedAt
		if age > int64(o.CapSeconds) {
			rdb.SafeDel(ctx, key)
			httpx.Error(c, ErrSessionExpired)
			return
		}

		ttl := min(int64(o.SlidingSeconds), int64(o.CapSeconds)-age)
		if err := rdb.Expire(ctx, key, time.Duration(ttl)*time.Second).Err(); err != nil {
			logger.Error(ctx, "session extend failed", zap.String("key", key), zap.Error(err))
		}
		ctx = scope.WithUser(ctx, uid)
		ctx = logger.Into(ctx, logger.From(ctx).With(zap.String("user_id", uid.String())))
		c.Request = c.Request.WithContext(ctx)
		c.Next()

	}
}

package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"nimbus.ai/pkg/client/redis"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/http/httpx"
	gmiddleware "nimbus.ai/pkg/middleware"
	"nimbus.ai/pkg/scope"
	"nimbus.ai/services/auth/internal/config"
	"nimbus.ai/services/auth/internal/errs"
	"nimbus.ai/services/auth/internal/model/enum"
	repository "nimbus.ai/services/auth/internal/repository/postgres"
)

func UserStatus(rdb *redis.Client, user repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		userID, ok := scope.User(ctx)
		if !ok {
			httpx.Error(c, gmiddleware.ErrSessionInvalid)
			return
		}

		cacheKey := config.UserStatusCacheKeyPrefix + userID.String()
		var status enum.UserStatus
		cached, cacheErr := rdb.Get(ctx, cacheKey).Result()
		if cacheErr == nil {
			status = enum.UserStatus(cached)
		} else {
			user, err := user.GetByID(ctx, userID.String())
			if err != nil {
				httpx.Error(c, httperr.From(err))
				return
			}
			status = user.Status
			rdb.SafeSet(ctx, cacheKey, string(status), time.Duration(config.UserStatusCacheTTLSeconds)*time.Second)
		}

		switch status {
		case enum.UserActive:
			c.Next()
		case enum.UserSuspended:
			httpx.Error(c, errs.UserSuspended)
		case enum.UserDisabled:
			httpx.Error(c, errs.UserDisabled)
		default:
			httpx.Error(c, gmiddleware.ErrSessionInvalid)
		}
	}
}

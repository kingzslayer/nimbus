package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/http/httpx"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/scope"
)

const UserHeader = "X-User-Id"

var ErrUserMissing = httperr.New("Unauthorized", http.StatusUnauthorized)

func User() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader(UserHeader)
		if raw == "" {
			httpx.Error(c, ErrUserMissing)
			return
		}

		uid, err := uuid.Parse(raw)
		if err != nil {
			httpx.Error(c, ErrUserMissing.Wrap(err))
			return
		}

		ctx := scope.WithUser(c.Request.Context(), uid)
		ctx = logger.Into(ctx, logger.From(ctx).With(zap.String("user_id", uid.String())))
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

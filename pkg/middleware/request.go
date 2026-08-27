package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/scope"
)

const (
	headerRequestID = "X-Request-ID"
)

func RequestContext(base *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(headerRequestID)
		if uuid.Validate(id) != nil {
			id = uuid.NewString()
		}
		c.Header(headerRequestID, id)

		ctx := scope.WithRequestID(c.Request.Context(), id)
		ctx = logger.Into(ctx, base.With(zap.String("request_id", id)))
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/health") {
			c.Next()
			return
		}

		start := time.Now()
		ctx := c.Request.Context()

		startFields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("client_ip", c.ClientIP()),
		}
		logger.Info(ctx, "request started", startFields...)

		c.Next()

		ctx = c.Request.Context()
		endFields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("client_ip", c.ClientIP()),
			zap.Int("status", c.Writer.Status()),
			zap.Int("bytes", c.Writer.Size()),
			zap.Duration("latency", time.Since(start)),
		}
		if uid, ok := scope.User(ctx); ok {
			endFields = append(endFields, zap.String("user_id", uid.String()))
		}
		if len(c.Errors) > 0 {
			endFields = append(endFields, zap.String("errors", c.Errors.String()))
		}
		logger.Info(ctx, "request completed", endFields...)
	}
}

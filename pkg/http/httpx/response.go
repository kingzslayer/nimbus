package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
)

type Response[T any] struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message,omitempty"`
	Data       T           `json:"data,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

func OK[T any](c *gin.Context, data T) {
	respond(c, http.StatusOK, true, "", data, nil)
}

func OKWithMessage[T any](c *gin.Context, message string, data T) {
	respond(c, http.StatusOK, true, message, data, nil)
}

func Created[T any](c *gin.Context, message string, data T) {
	respond(c, http.StatusCreated, true, message, data, nil)
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
	c.Abort()
}

func Paginated[T any](c *gin.Context, items T, q PageQuery, total int) {
	p := NewPagination(q.Page, q.PageSize, total)
	respond(c, http.StatusOK, true, "", items, &p)
}

func Error(c *gin.Context, err error) {
	var mbe *http.MaxBytesError
	if errors.As(err, &mbe) {
		logger.Warn(c.Request.Context(), "request body too large", zap.Int64("limit", mbe.Limit))
		respondError(c, http.StatusRequestEntityTooLarge, "Request body too large")
		return
	}
	var ae *httperr.HTTPError
	if errors.As(err, &ae) {
		if ae.Internal != nil {
			logger.Error(c.Request.Context(), "request failed", zap.Error(ae.Internal))
		}
		respondError(c, ae.HTTPStatus, ae.Message)
		return
	}
	logger.Error(c.Request.Context(), "unexpected error", zap.Error(err))
	respondError(c, http.StatusInternalServerError, "Something went wrong")
}

func respond[T any](c *gin.Context, status int, success bool, msg string, data T, p *Pagination) {
	c.JSON(status, Response[T]{
		Success: success, Message: msg, Data: data, Pagination: p,
	})
	c.Abort()
}

func respondError(c *gin.Context, status int, msg string) {
	c.JSON(status, Response[any]{
		Success: false, Message: msg,
	})
	c.Abort()
}

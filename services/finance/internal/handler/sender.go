package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/http/httpx"
	"nimbus.ai/pkg/scope"
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/model/mapper"
	"nimbus.ai/services/finance/internal/service"
)

type SenderHandler struct {
	senders service.SenderService
}

func NewSenderHandler(senders service.SenderService) *SenderHandler {
	return &SenderHandler{senders: senders}
}

func (h *SenderHandler) Parsers(c *gin.Context) {
	httpx.OK(c, dto.ParsersResponse{Keys: h.senders.Parsers(c.Request.Context())})
}

func (h *SenderHandler) List(c *gin.Context) {
	uid := scope.MustUser(c.Request.Context())
	senders, err := h.senders.List(c.Request.Context(), uid)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToSenderResponses(senders))
}

func (h *SenderHandler) Create(c *gin.Context) {
	var in dto.CreateSenderRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	uid := scope.MustUser(c.Request.Context())
	sender, err := h.senders.Create(c.Request.Context(), uid, in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, "Sender added", mapper.ToSenderResponse(*sender))
}

func (h *SenderHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	var in dto.UpdateSenderRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	uid := scope.MustUser(c.Request.Context())
	sender, err := h.senders.Update(c.Request.Context(), uid, id, in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToSenderResponse(*sender))
}

func (h *SenderHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	uid := scope.MustUser(c.Request.Context())
	if err := h.senders.Delete(c.Request.Context(), uid, id); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

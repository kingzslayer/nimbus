package handler

import (
	"github.com/gin-gonic/gin"

	"nimbus.ai/pkg/http/httpx"
	"nimbus.ai/pkg/scope"
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/model/mapper"
	"nimbus.ai/services/finance/internal/service"
)

type MessageHandler struct {
	sync         service.SyncService
	transactions service.TransactionService
}

func NewMessageHandler(
	sync service.SyncService,
	transactions service.TransactionService,
) *MessageHandler {
	return &MessageHandler{sync: sync, transactions: transactions}
}

func (h *MessageHandler) Unmatched(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)
	page := httpx.ParsePageQuery(c)

	messages, total, err := h.transactions.Unmatched(ctx, uid, page.Offset(), page.Limit())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Paginated(c, mapper.ToMessageResponses(messages), page, total)
}

func (h *MessageHandler) Replay(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	recovered, err := h.sync.Replay(ctx, uid)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, dto.ReplayResponse{Recovered: recovered})
}

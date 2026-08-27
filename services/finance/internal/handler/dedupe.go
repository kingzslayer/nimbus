package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"nimbus.ai/pkg/config"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/http/httpx"
	"nimbus.ai/pkg/scope"
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/model/mapper"
	"nimbus.ai/services/finance/internal/service"
	"nimbus.ai/services/finance/internal/utils"
)

type DedupeHandler struct {
	clock   *config.TimeConfig
	dedupes service.DedupeService
}

func NewDedupeHandler(clock *config.TimeConfig, dedupes service.DedupeService) *DedupeHandler {
	return &DedupeHandler{clock: clock, dedupes: dedupes}
}

func (h *DedupeHandler) Open(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)
	page := httpx.ParsePageQuery(c)

	transactions, total, err := h.dedupes.Open(ctx, uid, page.Offset(), page.Limit())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Paginated(c, mapper.ToTransactionResponses(transactions), page, total)
}

func (h *DedupeHandler) Mark(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	var in dto.MarkDuplicateRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	transaction, err := h.dedupes.Mark(ctx, uid, id, in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToTransactionResponse(*transaction))
}

func (h *DedupeHandler) Impact(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	from, to, err := utils.DateRange(ctx, c.Query("from"), c.Query("to"), h.clock.Location(), defaultRangeDays)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	summary, err := h.dedupes.Impact(ctx, uid, from, to)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, dto.DuplicateImpactResponse{
		OutMinor: summary.OutMinor,
		InMinor:  summary.InMinor,
		Count:    summary.Count,
	})
}

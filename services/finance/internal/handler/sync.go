package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"nimbus.ai/pkg/config"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/http/httpx"
	"nimbus.ai/pkg/scope"
	financeconfig "nimbus.ai/services/finance/internal/config"
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/model/enum"
	"nimbus.ai/services/finance/internal/model/mapper"
	"nimbus.ai/services/finance/internal/service"
	"nimbus.ai/services/finance/internal/utils"
)

const defaultRunHistory = 20

type SyncHandler struct {
	cfg   *financeconfig.SyncConfig
	clock *config.TimeConfig
	sync  service.SyncService
}

func NewSyncHandler(
	cfg *financeconfig.SyncConfig,
	clock *config.TimeConfig,
	sync service.SyncService,
) *SyncHandler {
	return &SyncHandler{cfg: cfg, clock: clock, sync: sync}
}

func (h *SyncHandler) Start(c *gin.Context) {
	var in dto.StartSyncRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	var from, to *time.Time
	if in.From != "" || in.To != "" {
		start, end, err := utils.DateRange(ctx, in.From, in.To, h.clock.Location(), h.cfg.BackfillDays())
		if err != nil {
			httpx.Error(c, err)
			return
		}
		from, to = &start, &end
	}

	run, err := h.sync.Start(ctx, uid, enum.SyncKind(in.Kind), from, to)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, "Sync started", mapper.ToSyncRunResponse(run))
}

func (h *SyncHandler) History(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	runs, err := h.sync.History(ctx, uid, defaultRunHistory)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToSyncRunResponses(runs))
}

func (h *SyncHandler) Status(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	run, err := h.sync.Status(ctx, uid, id)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToSyncRunResponse(run))
}

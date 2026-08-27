package handler

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"nimbus.ai/pkg/config"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/http/httpx"
	"nimbus.ai/pkg/scope"
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/model/enum"
	"nimbus.ai/services/finance/internal/model/mapper"
	"nimbus.ai/services/finance/internal/service"
	"nimbus.ai/services/finance/internal/utils"
)

const (
	defaultRangeDays  = 30
	defaultMerchants  = 8
	defaultOutliers   = 5
	defaultSeriesSize = "day"
)

type TransactionHandler struct {
	clock        *config.TimeConfig
	transactions service.TransactionService
	analytics    service.AnalyticsService
}

func NewTransactionHandler(
	clock *config.TimeConfig,
	transactions service.TransactionService,
	analytics service.AnalyticsService,
) *TransactionHandler {
	return &TransactionHandler{clock: clock, transactions: transactions, analytics: analytics}
}

func (h *TransactionHandler) List(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)
	page := httpx.ParsePageQuery(c)

	filter := dto.TransactionFilter{
		Direction:    enum.Direction(c.Query("direction")),
		Method:       enum.Method(c.Query("method")),
		Category:     c.Query("category"),
		Search:       c.Query("q"),
		DedupeStatus: enum.DedupeStatus(c.Query("dedupe_status")),
	}

	if raw := c.Query("uncategorised"); raw != "" {
		uncategorised, err := strconv.ParseBool(raw)
		if err != nil {
			httpx.Error(c, httperr.BadRequest.Wrap(err))
			return
		}
		filter.Uncategorised = uncategorised
	}

	if raw := c.Query("include_duplicates"); raw != "" {
		include, err := strconv.ParseBool(raw)
		if err != nil {
			httpx.Error(c, httperr.BadRequest.Wrap(err))
			return
		}
		filter.IncludeDuplicates = include
	}

	if c.Query("from") != "" || c.Query("to") != "" {
		start, end, err := utils.DateRange(ctx, c.Query("from"), c.Query("to"), h.clock.Location(), defaultRangeDays)
		if err != nil {
			httpx.Error(c, err)
			return
		}
		filter.From, filter.To = &start, &end
	}

	if raw := c.Query("needs_review"); raw != "" {
		needsReview, err := strconv.ParseBool(raw)
		if err != nil {
			httpx.Error(c, httperr.BadRequest.Wrap(err))
			return
		}
		filter.NeedsReview = &needsReview
	}

	transactions, total, err := h.transactions.List(ctx, uid, filter, page.Offset(), page.Limit())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Paginated(c, mapper.ToTransactionResponses(transactions), page, total)
}

func (h *TransactionHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	var in dto.UpdateTransactionRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	transaction, err := h.transactions.Update(ctx, uid, id, in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToTransactionResponse(*transaction))
}

func (h *TransactionHandler) Summary(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	from, to, err := utils.DateRange(ctx, c.Query("from"), c.Query("to"), h.clock.Location(), defaultRangeDays)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	summary, err := h.analytics.Summary(ctx, uid, from, to)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, summary)
}

func (h *TransactionHandler) Series(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	from, to, err := utils.DateRange(ctx, c.Query("from"), c.Query("to"), h.clock.Location(), defaultRangeDays)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	bucket := c.DefaultQuery("bucket", defaultSeriesSize)
	points, err := h.analytics.Series(ctx, uid, from, to, dto.Bucket(bucket))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToSeriesResponses(points))
}

func (h *TransactionHandler) Merchants(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	from, to, err := utils.DateRange(ctx, c.Query("from"), c.Query("to"), h.clock.Location(), defaultRangeDays)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	limit := defaultMerchants
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			httpx.Error(c, httperr.BadRequest.Wrap(err))
			return
		}
		limit = parsed
	}

	groups, err := h.analytics.Merchants(ctx, uid, from, to, limit)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToGroupResponses(groups))
}

func (h *TransactionHandler) Categories(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	from, to, err := utils.DateRange(ctx, c.Query("from"), c.Query("to"), h.clock.Location(), defaultRangeDays)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	groups, err := h.analytics.Categories(ctx, uid, from, to)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToGroupResponses(groups))
}

func (h *TransactionHandler) Deltas(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	from, to, err := utils.DateRange(ctx, c.Query("from"), c.Query("to"), h.clock.Location(), defaultRangeDays)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	deltas, err := h.analytics.Deltas(ctx, uid, from, to)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToDeltaResponses(deltas))
}

func (h *TransactionHandler) Recurring(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	recurring, err := h.analytics.Recurring(ctx, uid)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToRecurringResponses(recurring))
}

func (h *TransactionHandler) Outliers(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	from, to, err := utils.DateRange(ctx, c.Query("from"), c.Query("to"), h.clock.Location(), defaultRangeDays)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	limit := defaultOutliers
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			httpx.Error(c, httperr.BadRequest.Wrap(err))
			return
		}
		limit = parsed
	}

	outliers, err := h.analytics.Outliers(ctx, uid, from, to, limit)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToOutlierResponses(outliers))
}

func (h *TransactionHandler) Health(c *gin.Context) {
	ctx := c.Request.Context()
	uid := scope.MustUser(ctx)

	health, err := h.analytics.Health(ctx, uid)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToHealthResponse(health, time.Now().In(h.clock.Location())))
}

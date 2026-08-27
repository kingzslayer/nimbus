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

type CategoryHandler struct {
	categories service.CategoryService
}

func NewCategoryHandler(categories service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categories: categories}
}

func (h *CategoryHandler) List(c *gin.Context) {
	uid := scope.MustUser(c.Request.Context())
	categories, err := h.categories.ListCategories(c.Request.Context(), uid)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToCategoryResponses(categories))
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var in dto.CreateCategoryRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	uid := scope.MustUser(c.Request.Context())
	category, err := h.categories.CreateCategory(c.Request.Context(), uid, in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, "Category added", mapper.ToCategoryResponse(*category))
}

func (h *CategoryHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	var in dto.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	uid := scope.MustUser(c.Request.Context())
	category, err := h.categories.UpdateCategory(c.Request.Context(), uid, id, in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToCategoryResponse(*category))
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	uid := scope.MustUser(c.Request.Context())
	if err := h.categories.DeleteCategory(c.Request.Context(), uid, id); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *CategoryHandler) ListRules(c *gin.Context) {
	uid := scope.MustUser(c.Request.Context())
	rules, matches, err := h.categories.ListRules(c.Request.Context(), uid)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToRuleResponses(rules, matches))
}

func (h *CategoryHandler) CreateRule(c *gin.Context) {
	var in dto.CreateRuleRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	uid := scope.MustUser(c.Request.Context())
	rule, err := h.categories.CreateRule(c.Request.Context(), uid, in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, "Rule added", mapper.ToRuleResponse(*rule, 0))
}

func (h *CategoryHandler) UpdateRule(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	var in dto.UpdateRuleRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	uid := scope.MustUser(c.Request.Context())
	rule, err := h.categories.UpdateRule(c.Request.Context(), uid, id, in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToRuleResponse(*rule, 0))
}

func (h *CategoryHandler) DeleteRule(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}

	uid := scope.MustUser(c.Request.Context())
	if err := h.categories.DeleteRule(c.Request.Context(), uid, id); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *CategoryHandler) Rerun(c *gin.Context) {
	uid := scope.MustUser(c.Request.Context())
	report, err := h.categories.Rerun(c.Request.Context(), uid)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, report)
}

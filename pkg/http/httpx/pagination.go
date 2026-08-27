package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

type PageQuery struct {
	Page     int
	PageSize int
}

type Pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

func NewPagination(page, pageSize, total int) Pagination {
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	totalPages := (total + pageSize - 1) / pageSize
	return Pagination{
		Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages,
	}
}

func ParsePageQuery(c *gin.Context) PageQuery {
	page, _ := strconv.Atoi(c.Query("page"))
	if page < 1 {
		page = 1
	}
	size, _ := strconv.Atoi(c.Query("page_size"))
	if size <= 0 {
		size = defaultPageSize
	}
	if size > maxPageSize {
		size = maxPageSize
	}
	return PageQuery{Page: page, PageSize: size}
}

func (p PageQuery) Offset() int { return (p.Page - 1) * p.PageSize }
func (p PageQuery) Limit() int  { return p.PageSize }

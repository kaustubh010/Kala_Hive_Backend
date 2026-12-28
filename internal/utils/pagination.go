package utils

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
)

func ParsePagination(ctx *gin.Context) (page, limit, offset int) {
	page = 1
	limit = 20

	if raw := ctx.Query("page"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			page = v
		}
	}
	if raw := ctx.Query("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}
	offset = (page - 1) * limit
	return page, limit, offset
}

func BuildPaginationMeta(page, limit int, total int64) response.PaginationMeta {
	totalPages := (total + int64(limit) - 1) / int64(limit)
	return response.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

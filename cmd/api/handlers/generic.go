package handlers

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ListOptions struct {
	Page  int
	Limit int
}

type ListResponse[TItem any] struct {
	Items []TItem `json:"items"`
	Total int     `json:"total"`
	Page  int     `json:"page"`
	Limit int     `json:"limit"`
}

func ListHandler[T any](fetch func(ctx context.Context, opts ListOptions) ([]T, int, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		opts := parseListOptions(c)
		items, total, err := fetch(c.Request.Context(), opts)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, ListResponse[T]{Items: items, Total: total, Page: opts.Page, Limit: opts.Limit})
	}
}

func parseListOptions(c *gin.Context) ListOptions {
	const defaultPage = 1
	const defaultLimit = 100
	page, _ := strconv.Atoi(c.DefaultQuery("page", fmt.Sprint(defaultPage)))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", fmt.Sprint(defaultLimit)))
	if page < 1 {
		page = defaultPage
	}
	if limit < 1 {
		limit = defaultLimit
	}
	return ListOptions{Page: page, Limit: limit}
}

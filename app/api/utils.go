package api

import (
	"fmt"
	"net/http"
	"strconv"
)

type PaginationParams struct {
	Offset int
	Limit  int
}

func ParseIntParam(r *http.Request, key string, defaultValue int) int {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultValue
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return parsed
}

func ParsePaginationParams(r *http.Request) (PaginationParams, error) {
	const (
		defaultOffset = 0
		defaultLimit  = 10
		minLimit      = 1
		maxLimit      = 100
	)

	offsetStr := r.URL.Query().Get("offset")
	limitStr := r.URL.Query().Get("limit")

	offset := defaultOffset
	limit := defaultLimit

	if offsetStr != "" {
		parsed, err := strconv.Atoi(offsetStr)
		if err != nil {
			return PaginationParams{}, fmt.Errorf("offset must be a valid integer")
		}
		if parsed < 0 {
			return PaginationParams{}, fmt.Errorf("offset must be greater than or equal to 0")
		}
		offset = parsed
	}

	if limitStr != "" {
		parsed, err := strconv.Atoi(limitStr)
		if err != nil {
			return PaginationParams{}, fmt.Errorf("limit must be a valid integer")
		}
		if parsed < minLimit {
			return PaginationParams{}, fmt.Errorf("limit must be greater than or equal to %d", minLimit)
		}
		if parsed > maxLimit {
			return PaginationParams{}, fmt.Errorf("limit must be less than or equal to %d", maxLimit)
		}
		limit = parsed
	}

	return PaginationParams{
		Offset: offset,
		Limit:  limit,
	}, nil
}

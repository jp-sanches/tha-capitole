package api

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/shopspring/decimal"
)

type PaginationParams struct {
	Offset int
	Limit  int
}

type FilterParams struct {
	Category      string
	PriceLessThan *decimal.Decimal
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

func ParseFilterParams(r *http.Request) (FilterParams, error) {
	filters := FilterParams{}

	category := r.URL.Query().Get("category")
	if category != "" {
		filters.Category = category
	}

	priceLessThanStr := r.URL.Query().Get("price_less_than")
	if priceLessThanStr != "" {
		price, err := decimal.NewFromString(priceLessThanStr)
		if err != nil {
			return FilterParams{}, fmt.Errorf("price_less_than must be a valid decimal number")
		}
		if price.LessThanOrEqual(decimal.Zero) {
			return FilterParams{}, fmt.Errorf("price_less_than must be greater than 0")
		}
		filters.PriceLessThan = &price
	}

	return filters, nil
}

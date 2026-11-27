package httputils

import (
	"fmt"
	"net/http"
	"strconv"
)

type PaginationMeta struct {
	Page       int  `json:"page"`
	Limit      int  `json:"limit"`
	TotalCount int  `json:"total_count"`
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
}

func BuildPaginationMeta(page, limit, totalCount int) PaginationMeta {
	totalPages := (totalCount + limit - 1) / limit

	return PaginationMeta{
		Page:       page,
		Limit:      limit,
		TotalCount: totalCount,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
	}
}

func ParsePaginationQuery(r *http.Request) (page, limit int, err error) {
	page = 1
	limit = 20

	query := r.URL.Query()

	if p := query.Get("page"); p != "" {
		value, errParse := strconv.Atoi(p)
		if errParse != nil || value < 1 {
			return 0, 0, fmt.Errorf("page must be a positive integer")
		}

		page = value
	}

	if l := query.Get("limit"); l != "" {
		value, errParse := strconv.Atoi(l)
		if errParse != nil || value < 1 {
			return 0, 0, fmt.Errorf("limit must be a positive integer")
		}

		if value > 100 {
			value = 100
		}

		limit = value
	}

	return page, limit, nil
}

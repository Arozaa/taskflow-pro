// Package pagination provides a reusable pagination struct and helpers.
// Every list endpoint in the API uses this same envelope, giving clients
// a consistent experience across all resources.
package pagination

import (
	"net/http"
	"strconv"
)

const (
	DefaultPage  = 1
	DefaultLimit = 20
	MaxLimit     = 100
)

// Params holds the pagination inputs parsed from query string.
type Params struct {
	Page  int
	Limit int
}

// Offset calculates the SQL OFFSET value.
// For Page=1, Offset=0. For Page=2, Offset=Limit. Etc.
func (p Params) Offset() int {
	return (p.Page - 1) * p.Limit
}

// Meta is included in every paginated list response.
// Clients use TotalPages and Page to render pagination controls.
type Meta struct {
	Page       int  `json:"page"`
	Limit      int  `json:"limit"`
	Total      int64 `json:"total"`       // total records matching the query
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_prev"`
}

// Response is the standard paginated list envelope.
// T is the item type (e.g., []domain.Task).
type Response[T any] struct {
	Data []T  `json:"data"`
	Meta Meta `json:"meta"`
}

// NewMeta computes pagination metadata from query params and a total count.
func NewMeta(p Params, total int64) Meta {
	totalPages := int(total) / p.Limit
	if int(total)%p.Limit != 0 {
		totalPages++
	}
	if totalPages == 0 {
		totalPages = 1
	}
	return Meta{
		Page:       p.Page,
		Limit:      p.Limit,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    p.Page < totalPages,
		HasPrev:    p.Page > 1,
	}
}

// ParseFromRequest extracts page and limit from query parameters,
// applies defaults and enforces the max limit cap.
func ParseFromRequest(r *http.Request) Params {
	p := Params{
		Page:  DefaultPage,
		Limit: DefaultLimit,
	}

	if v := r.URL.Query().Get("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			p.Page = n
		}
	}

	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			if n > MaxLimit {
				n = MaxLimit
			}
			p.Limit = n
		}
	}

	return p
}

// NewResponse constructs the paginated response envelope.
func NewResponse[T any](data []T, meta Meta) Response[T] {
	// Ensure we never return null for the data array — return [] not null.
	if data == nil {
		data = []T{}
	}
	return Response[T]{Data: data, Meta: meta}
}

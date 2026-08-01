package pagination_test

import (
	"net/http/httptest"
	"testing"

	"github.com/Arozaa/taskflow-pro/internal/pkg/pagination"
)

func TestParseFromRequest(t *testing.T) {
	tests := []struct {
		name          string
		query         string
		expectedPage  int
		expectedLimit int
	}{
		{"defaults", "", 1, 20},
		{"custom values", "?page=3&limit=50", 3, 50},
		{"limit capped at 100", "?page=1&limit=500", 1, 100},
		{"page defaults when invalid", "?page=abc", 1, 20},
		{"page defaults when zero", "?page=0", 1, 20},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/test"+tc.query, nil)
			p := pagination.ParseFromRequest(r)

			if p.Page != tc.expectedPage {
				t.Errorf("Page: expected %d, got %d", tc.expectedPage, p.Page)
			}
			if p.Limit != tc.expectedLimit {
				t.Errorf("Limit: expected %d, got %d", tc.expectedLimit, p.Limit)
			}
		})
	}
}

func TestOffset(t *testing.T) {
	tests := []struct {
		page, limit, expectedOffset int
	}{
		{1, 20, 0},
		{2, 20, 20},
		{3, 10, 20},
		{5, 25, 100},
	}

	for _, tc := range tests {
		p := pagination.Params{Page: tc.page, Limit: tc.limit}
		if got := p.Offset(); got != tc.expectedOffset {
			t.Errorf("Page=%d Limit=%d: expected offset %d, got %d",
				tc.page, tc.limit, tc.expectedOffset, got)
		}
	}
}

func TestNewMeta(t *testing.T) {
	p := pagination.Params{Page: 2, Limit: 10}
	meta := pagination.NewMeta(p, 55)

	if meta.TotalPages != 6 {
		t.Errorf("expected 6 total pages for 55 items / 10 per page, got %d", meta.TotalPages)
	}
	if !meta.HasPrev {
		t.Error("page 2 should have previous page")
	}
	if !meta.HasNext {
		t.Error("page 2 of 6 should have next page")
	}
}

func TestNewMetaLastPage(t *testing.T) {
	p := pagination.Params{Page: 3, Limit: 10}
	meta := pagination.NewMeta(p, 30)

	if meta.HasNext {
		t.Error("last page should not have next")
	}
}

func TestNewResponseNilSafety(t *testing.T) {
	// Nil slice should become empty JSON array, not null
	meta := pagination.NewMeta(pagination.Params{Page: 1, Limit: 20}, 0)
	resp := pagination.NewResponse[string](nil, meta)

	if resp.Data == nil {
		t.Error("Data should never be nil — should be empty slice")
	}
}

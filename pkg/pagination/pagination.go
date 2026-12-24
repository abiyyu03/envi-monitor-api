// Package pagination holds page-based pagination and sorting shared by list endpoints.
package pagination

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"gorm.io/gorm"
)

const (
	DefaultPageSize = 50
	MaxPageSize     = 500
)

// Page is a validated page request. Page numbers start at 1.
type Page struct {
	Number int
	Size   int
}

// NewPage applies defaults (page 1, DefaultPageSize) to zero values. Its error
// is always a validation message fit to show the API client.
func NewPage(number, size int) (Page, error) {
	if number == 0 {
		number = 1
	}
	if size == 0 {
		size = DefaultPageSize
	}
	if number < 1 {
		return Page{}, errors.New("page must be 1 or more")
	}
	if size < 1 || size > MaxPageSize {
		return Page{}, fmt.Errorf("page_size must be between 1 and %d", MaxPageSize)
	}
	return Page{Number: number, Size: size}, nil
}

func (p Page) Offset() int { return (p.Number - 1) * p.Size }

// Scope adds LIMIT and OFFSET to a gorm query: db.Scopes(page.Scope).
func (p Page) Scope(db *gorm.DB) *gorm.DB {
	return db.Limit(p.Size).Offset(p.Offset())
}

// Meta describes where a page sits in the whole result.
type Meta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

func (p Page) Meta(totalItems int64) Meta {
	return Meta{
		Page:       p.Number,
		PageSize:   p.Size,
		TotalItems: totalItems,
		TotalPages: int((totalItems + int64(p.Size) - 1) / int64(p.Size)),
	}
}

// Sort is a validated ORDER BY on one whitelisted column.
type Sort struct {
	Column string
	Desc   bool
}

// NewSort checks field against allowed (API field name → SQL column) and order
// against "asc"/"desc". Empty values fall back to defaultField and defaultDesc.
// Only whitelisted columns ever reach the SQL, so the result is safe to
// interpolate. Its error is always a validation message fit to show the client.
func NewSort(field, order string, allowed map[string]string, defaultField string, defaultDesc bool) (Sort, error) {
	if field == "" {
		field = defaultField
	}
	column, ok := allowed[field]
	if !ok {
		names := make([]string, 0, len(allowed))
		for name := range allowed {
			names = append(names, name)
		}
		slices.Sort(names)
		return Sort{}, fmt.Errorf("sort must be one of %s", strings.Join(names, ", "))
	}

	desc := defaultDesc
	switch strings.ToLower(order) {
	case "":
	case "asc":
		desc = false
	case "desc":
		desc = true
	default:
		return Sort{}, errors.New("order must be asc or desc")
	}

	return Sort{Column: column, Desc: desc}, nil
}

// Clause renders the ORDER BY expression with NULLs last, followed by the
// tie-breakers so rows with equal values keep a stable order across pages.
func (s Sort) Clause(tieBreakers ...string) string {
	dir := "ASC"
	if s.Desc {
		dir = "DESC"
	}
	parts := []string{fmt.Sprintf("%s %s NULLS LAST", s.Column, dir)}
	for _, t := range tieBreakers {
		if t != s.Column {
			parts = append(parts, fmt.Sprintf("%s %s", t, dir))
		}
	}
	return strings.Join(parts, ", ")
}

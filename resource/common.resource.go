package resource

import "math"

// PaginationQueryParam is a pagination query param
type PaginationQueryParam struct {
	Query  string `form:"query" json:"query"`
	Sort   string `form:"sort" json:"sort"`
	Order  string `form:"order" json:"order"`
	Limit  int    `form:"limit,default=10" json:"limit"`
	Offset int    `form:"offset,default=0" json:"offset"`
	Slug   string `form:"slug" json:"slug"`
	Status string `form:"status" json:"status"`
}

// Meta is a meta response
type Meta struct {
	Total       int `json:"total"`
	Limit       int `json:"limit"`
	Offset      int `json:"offset"`
	CurrentPage int `json:"current_page"`
	TotalPage   int `json:"total_page"`
}

// BuildMeta constructs pagination metadata from total records, limit, and offset.
func BuildMeta(total int64, limit, offset int) *Meta {
	meta := &Meta{
		Total:       int(total),
		Limit:       limit,
		Offset:      offset,
		CurrentPage: 0,
		TotalPage:   0,
	}

	if limit > 0 {
		meta.CurrentPage = (offset / limit) + 1
		meta.TotalPage = int(math.Ceil(float64(total) / float64(limit)))
	}

	return meta
}

// List is a generic list response with meta
type List[T any] struct {
	List []T   `json:"list"`
	Meta *Meta `json:"meta"`
}

// NewList maps entities into DTOs and wraps them with meta
func NewList[E any, R any](entities []E, mapper func(E) R, meta *Meta) List[R] {
	list := make([]R, 0, len(entities))
	for _, e := range entities {
		list = append(list, mapper(e))
	}
	return List[R]{
		List: list,
		Meta: meta,
	}
}

// NewResourceList maps entities into DTOs and wraps them with meta
func NewResourceList[E any, R any](entities []E, mapper func(E) R) []R {
	list := make([]R, 0, len(entities))
	for _, e := range entities {
		list = append(list, mapper(e))
	}
	return list
}

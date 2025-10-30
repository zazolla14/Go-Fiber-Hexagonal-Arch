package model

import (
	"encoding/json"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type Pagination struct {
	Total       int64 `json:"total"`
	Limit       int64 `json:"limit"`
	Page        int64 `json:"page"`
	Offset      int64 `json:"offset"`
	CurrentPage int64 `json:"current_page"`
	LastPage    int64 `json:"last_page"`
	TotalPage   int64 `json:"total_page"`
}

type Response struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Meta    *Pagination `json:"meta,omitempty"`
}

func PaginationEntityToModel(p entity.Pagination) Pagination {
	return Pagination{
		Total:     p.Total,
		Limit:     p.Limit,
		Page:      p.Page,
		TotalPage: p.TotalPage,
		Offset:    p.Offset,
		CurrentPage: func() int64 {
			if p.CurrentPage <= 0 {
				return 1
			}
			return p.CurrentPage
		}(),
		LastPage: func() int64 {
			if p.LastPage <= 0 {
				return 1
			}
			return p.LastPage
		}(),
	}
}

func (r Response) Marshal() []byte {
	responseJson, _ := json.Marshal(r)
	return responseJson
}

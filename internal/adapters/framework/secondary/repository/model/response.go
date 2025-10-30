package model

import (
	"encoding/json"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type Response struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Meta    *Pagination `json:"meta,omitempty"`
}

type Pagination struct {
	Total       int64 `bson:"total"`
	Limit       int64 `bson:"limit"`
	Page        int64 `bson:"page"`
	Offset      int64 `bson:"offset"`
	CurrentPage int64 `bson:"current_page"`
	LastPage    int64 `bson:"last_page"`
	TotalPage   int64 `bson:"total_page"`
}

func (p Pagination) ToDomain() entity.Pagination {
	return entity.Pagination{
		Total:       p.Total,
		Limit:       p.Limit,
		Page:        p.Page,
		TotalPage:   p.TotalPage,
		Offset:      p.Offset,
		CurrentPage: p.CurrentPage,
		LastPage:    p.LastPage,
	}
}

func PaginationEntityToRepo(p entity.Pagination) Pagination {
	return Pagination{
		Total:       p.Total,
		Limit:       p.Limit,
		Page:        p.Page,
		TotalPage:   p.TotalPage,
		Offset:      p.Offset,
		CurrentPage: p.CurrentPage,
		LastPage:    p.LastPage,
	}
}

func (r Response) Marshal() []byte {
	responseJson, _ := json.Marshal(r)
	return responseJson
}

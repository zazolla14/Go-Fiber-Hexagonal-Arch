package model

import "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"

type Product struct {
	Id        string        `json:"id"`
	Code      string        `json:"code"`
	Name      string        `json:"name"`
	Status    entity.Status `json:"status"`
	CreatedAt int64         `json:"created_at"`
	CreatedBy int64         `json:"created_by"`
	UpdatedAt int64         `json:"updated_at"`
	UpdatedBy int64         `json:"updated_by"`
	DeletedAt int64         `json:"deleted_at"`
	DeletedBy int64         `json:"deleted_by"`
}

type ProductFilter struct {
	Keyword       string               `json:"keyword" query:"keyword"`
	Status        entity.Status        `json:"status" query:"status"`
	SortField     string               `json:"sort_field" query:"sort_field"`
	SortDirection entity.SortDirection `json:"sort_direction" query:"sort_direction"`
	Page          int64                `json:"page" query:"page"`
	Limit         int64                `json:"limit" query:"limit"`
}

func (p Product) ToDomain() entity.Product {
	return entity.Product{
		Id:        p.Id,
		Code:      p.Code,
		Name:      p.Name,
		Status:    p.Status,
		CreatedAt: p.CreatedAt,
		CreatedBy: p.CreatedBy,
		UpdatedAt: p.UpdatedAt,
		UpdatedBy: p.UpdatedBy,
		DeletedAt: p.DeletedAt,
		DeletedBy: p.DeletedBy,
	}
}

func ProductDomainToModel(p entity.Product) Product {
	return Product{
		Id:        p.Id,
		Code:      p.Code,
		Name:      p.Name,
		Status:    p.Status,
		CreatedAt: p.CreatedAt,
		CreatedBy: p.CreatedBy,
		UpdatedAt: p.UpdatedAt,
		UpdatedBy: p.UpdatedBy,
		DeletedAt: p.DeletedAt,
		DeletedBy: p.DeletedBy,
	}
}

func ArrayProductToDomain(products []Product) []entity.Product {
	var result []entity.Product
	for _, product := range products {
		result = append(result, product.ToDomain())
	}
	return result
}

package model

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Product struct {
	Id        primitive.ObjectID `bson:"_id,omitempty"`
	Code      string             `bson:"code"`
	Name      string             `bson:"name"`
	Status    entity.Status      `bson:"status"`
	CreatedAt int64              `bson:"created_at"`
	CreatedBy int64              `bson:"created_by"`
	UpdatedAt int64              `bson:"updated_at"`
	UpdatedBy int64              `bson:"updated_by"`
	DeletedAt int64              `bson:"deleted_at"`
	DeletedBy int64              `bson:"deleted_by"`
}
type ProductFilter struct {
	Keyword       string
	Status        entity.Status
	SortField     string
	SortDirection entity.SortDirection
	Page          int64
	Limit         int64
}

func (p Product) ToDomain() entity.Product {
	return entity.Product{
		Id:        p.Id.Hex(),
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

func ProductEntityToRepo(p entity.Product) Product {
	id, _ := primitive.ObjectIDFromHex(p.Id)
	return Product{
		Id:        id,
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

func (p ProductFilter) ToDomain() entity.ProductFilter {
	return entity.ProductFilter{
		Keyword:       p.Keyword,
		Status:        p.Status,
		SortField:     p.SortField,
		SortDirection: p.SortDirection,
		Page:          p.Page,
		Limit:         p.Limit,
	}
}

func ProductFilterEntityToRepo(p entity.ProductFilter) ProductFilter {
	return ProductFilter{
		Keyword:       p.Keyword,
		Status:        p.Status,
		SortField:     p.SortField,
		SortDirection: p.SortDirection,
		Page:          p.Page,
		Limit:         p.Limit,
	}
}

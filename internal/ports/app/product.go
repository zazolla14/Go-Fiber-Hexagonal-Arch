package app

import (
	"context"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type ProductInterface interface {
	CreateProduct(context.Context, entity.Product) (entity.Product, error)
	EditProduct(context.Context, entity.Product) (entity.Product, error)
	DeleteProduct(context.Context, entity.Product) (entity.Product, error)
	GetProductById(context.Context, string) (entity.Product, error)
	GetProductList(context.Context, entity.ProductFilter) ([]entity.Product, entity.Pagination, error)
	BulkCreateProduct(context.Context, []entity.Product) error
	BulkCreateProductConsumer(context.Context, []entity.Product, string) error
	GetProductByIdFromRPC(context.Context, string) (*entity.Product, error)
}

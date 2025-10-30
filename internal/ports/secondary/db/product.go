package db

import (
	"context"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"go.mongodb.org/mongo-driver/mongo"
)

// Repository , interface acting like a port for the database implementation
type ProductDBInterface interface {
	InsertProduct(context.Context, entity.Product) (entity.Product, error)
	UpdateProduct(context.Context, entity.Product) (entity.Product, error)
	DeleteProduct(context.Context, entity.Product) (entity.Product, error)
	GetProductById(context.Context, string) (entity.Product, error)
	GetProductList(context.Context, entity.ProductFilter) ([]entity.Product, entity.Pagination, error)
	BulkInsertProduct(context.Context, []entity.Product) error
	GetClient() *mongo.Client
}

package cache

import (
	"context"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

// Repository , interface acting like a port for the database implementation
type ProductCacheInterface interface {
	SetProduct(context.Context, entity.Product) error
	DeleteProduct(context.Context, entity.Product) error
	GetProductById(context.Context, string) (entity.Product, error)
}

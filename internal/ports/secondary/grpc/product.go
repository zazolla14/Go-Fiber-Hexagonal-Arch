package grpc

import (
	"context"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type ProductGrpcInterface interface {
	GetProductById(ctx context.Context, ID string) (*entity.Product, error)
}

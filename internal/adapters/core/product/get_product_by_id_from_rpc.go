package product

import (
	"context"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (p product) GetProductByIdFromRPC(ctx context.Context, id string) (response *entity.Product, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:core:product:GetProductByIdFromRPC")
	defer span.End()

	return p.productClient.GetProductById(ctx, id)
}

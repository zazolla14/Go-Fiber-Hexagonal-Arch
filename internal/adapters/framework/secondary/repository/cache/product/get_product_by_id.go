package cache

import (
	"context"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (client *productCache) GetProductById(ctx context.Context, id string) (response entity.Product, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:cache:product:GetProductById")
	defer span.End()

	//TODO implement me
	return response, nil
}

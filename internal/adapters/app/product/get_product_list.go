package product

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (p product) GetProductList(ctx context.Context, request entity.ProductFilter) (response []entity.Product, pagination entity.Pagination, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:app:product:GetProductList")
	defer span.End()

	response, pagination, err = p.db.GetProductList(ctx, request)
	if err != nil {
		slog.ErrorContext(ctx, "failed to get product list", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to get product list")
		return response, pagination, err
	}

	return response, pagination, nil
}

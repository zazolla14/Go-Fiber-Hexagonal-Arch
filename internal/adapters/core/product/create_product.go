package product

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (p product) CreateProduct(ctx context.Context, request entity.Product) (response entity.Product, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:core:product:CreateProduct")
	defer span.End()

	response, err = p.db.InsertProduct(ctx, request)
	if err != nil {
		slog.ErrorContext(ctx, "failed to insert product", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to insert product")
		return response, err
	}

	err = p.cache.SetProduct(ctx, response)
	if err != nil {
		slog.ErrorContext(ctx, "failed to set product to redis", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to set product to redis")
		return response, err
	}

	return response, nil
}

package product

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (p product) GetProductById(ctx context.Context, id string) (response entity.Product, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:core:product:GetProductById")
	defer span.End()

	response, err = p.cache.GetProductById(ctx, id)
	if err != nil {
		slog.WarnContext(ctx, "failed to get product from redis", slog.String(entity.Error, err.Error()))
	}
	if response.Id != "" {
		return response, nil
	}

	response, err = p.db.GetProductById(ctx, id)
	if err != nil {
		slog.ErrorContext(ctx, "failed to get product from database", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to get product from database")
		return response, err
	}

	return response, nil
}

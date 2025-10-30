package product

import (
	"context"
	"log/slog"
	"time"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (p product) DeleteProduct(ctx context.Context, request entity.Product) (response entity.Product, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:core:product:DeleteProduct")
	defer span.End()

	request.Status = entity.StatusDeleted
	request.DeletedAt = time.Now().UTC().Unix()
	response, err = p.db.DeleteProduct(ctx, request)
	if err != nil {
		slog.ErrorContext(ctx, "failed to delete product", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to delete product")
		return response, err
	}

	err = p.cache.DeleteProduct(ctx, response)
	if err != nil {
		slog.ErrorContext(ctx, "failed to delete product in redis", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to delete product in redis")
		return response, err
	}

	return response, nil
}

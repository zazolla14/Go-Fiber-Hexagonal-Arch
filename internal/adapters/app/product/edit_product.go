package product

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (p product) EditProduct(ctx context.Context, request entity.Product) (response entity.Product, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:app:product:EditProduct")
	defer span.End()

	response, err = p.core.EditProduct(ctx, request)
	if err != nil {
		slog.ErrorContext(ctx, "failed to edit product", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to edit product")
		return response, err
	}

	return response, nil
}

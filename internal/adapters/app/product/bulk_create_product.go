package product

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (p product) BulkCreateProduct(ctx context.Context, request []entity.Product) (err error) {

	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:app:product:BulkCreateProduct")
	defer span.End()

	err = p.core.BulkCreateProduct(ctx, request)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to bulk create product", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to bulk create product")
		return err
	}

	return nil
}

package product

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (p product) BulkCreateProductConsumer(ctx context.Context, request []entity.Product, eventID string) (err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:app:product:BulkCreateProductConsumer")
	defer span.End()

	err = p.core.BulkCreateProductConsumer(ctx, request, eventID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to bulk create product consumer", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to bulk create product consumer")
		return err
	}

	return nil
}

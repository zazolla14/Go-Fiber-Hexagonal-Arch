package product

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/db/transaction"
	"gitlab.edot.id/edot/core-api/sdk/sdk-event-manager-go/emx"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"go.mongodb.org/mongo-driver/mongo"
)

func (p product) BulkCreateProductConsumer(ctx context.Context, request []entity.Product, eventID string) (err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:core:product:BulkCreateProductConsumer")
	defer span.End()

	err = transaction.WithTransaction(ctx, p.db.GetClient(), func(sessionContext mongo.SessionContext) error {
		err = p.db.BulkInsertProduct(sessionContext, request)
		if err != nil {
			_ = emx.MarkAsFailed(ctx, eventID, "failed to bulk insert product")
			slog.ErrorContext(ctx, "failed to bulk insert product", slog.String(entity.Error, err.Error()))
			otelx.SetOpenTelemetryError(span, err, "failed to bulk insert product")
			return err
		}

		// mark as completed ( SHOULD BE CALLED IF THE PROCESSING IS SUCCESSFUL, IF NOT THE PROCESSING WILL BE CANCELLED AFTER 1 HOUR OF PROCESSING)
		err = emx.MarkAsCompleted(sessionContext, eventID, "completed request")
		if err != nil {
			_ = emx.MarkAsFailed(ctx, eventID, "failed to mark as completed")
			slog.ErrorContext(ctx, "failed to mark as completed", slog.String(entity.Error, err.Error()))
			otelx.SetOpenTelemetryError(span, err, "failed to mark as completed")
			return err
		}

		return nil
	})
	if err != nil {
		_ = emx.MarkAsFailed(ctx, eventID, "failed to run transaction")
		slog.ErrorContext(ctx, "failed to run transaction", "err", err)
		otelx.SetOpenTelemetryError(span, err, "failed to run transaction")
		return err
	}

	return nil
}

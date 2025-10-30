package product

import (
	"context"
	"encoding/json"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	emxConfig "gitlab.edot.id/edot/core-api/sdk/sdk-event-manager-go/config"
	mqxConfig "gitlab.edot.id/edot/core-api/sdk/sdk-mq-go/config"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (p product) BulkCreateProduct(ctx context.Context, request []entity.Product) (err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:core:product:BulkCreateProduct")
	defer span.End()

	// Implement the message publishing logic
	body, err := json.Marshal(request)
	if err != nil {
		slog.ErrorContext(ctx, "failed to marshal event", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to marshal event")
		return err
	}

	err = p.event.CreateEvent(ctx, entity.Event{
		Exchange:      string(mqxConfig.ExchangeTest),
		RoutingKey:    string(mqxConfig.RoutingTest),
		Message:       string(body),
		Source:        "boilerplate",
		MQClusterName: mqxConfig.Esuite.String(),
		DBClusterName: emxConfig.EsuiteDBCluster,
	})
	if err != nil {
		slog.ErrorContext(ctx, "failed to create event", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to create event")
		return err
	}

	return nil
}

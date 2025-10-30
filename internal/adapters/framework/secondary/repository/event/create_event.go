package event

import (
	"context"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/core-api/sdk/sdk-event-manager-go/emx"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (client *eventClient) CreateEvent(ctx context.Context, request entity.Event) (err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:event:CreateEvent")
	defer span.End()

	err = emx.CreateEvent(ctx, request.Exchange, request.RoutingKey, request.Message, request.Source, request.MQClusterName, request.DBClusterName)
	if err != nil {
		otelx.SetOpenTelemetryError(span, err, "failed to create event")
		return err
	}
	return nil
}

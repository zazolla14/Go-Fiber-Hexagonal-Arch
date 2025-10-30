package product

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	uerr "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/util/error"
	mqxConfig "gitlab.edot.id/edot/core-api/sdk/sdk-mq-go/config"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a *adapter) DeleteProduct(ctx context.Context, deliveries <-chan amqp.Delivery, consumerStopProcessing chan struct{}) {
	ctx, span := otelx.Tracer().Start(ctx, "handler:mq:product:DeleteProduct")
	defer span.End()

	for msg := range deliveries {
		func() {
			otelx.AddTotalMQRequest(ctx)

			defer func() {
				if r := recover(); r != nil {
					// Log the panic and convert it to an error
					err := fmt.Errorf("panic recovered: %v", r)
					slog.ErrorContext(ctx, uerr.PanicWhileProcessingMessage, slog.Any(entity.Error, err))

					// Acknowledge the message to prevent reprocessing
					if ackErr := msg.Ack(false); ackErr != nil {
						slog.ErrorContext(ctx, uerr.FailedToAcknowledgeMessage, slog.Any(entity.Error, ackErr))
						otelx.SetOpenTelemetryError(span, err, uerr.FailedToAcknowledgeMessage)
					}
				}
			}()

			var request entity.Product

			slog.DebugContext(ctx, "Received message", slog.String(entity.Message, fmt.Sprintf("%+v", msg)), slog.Any(entity.Topic, mqxConfig.TriggerProductDelete))

			err := json.Unmarshal(msg.Body, &request)
			if err != nil {
				otelx.AddTotalErrorMQ(ctx)
				slog.ErrorContext(ctx, uerr.FailedToUnmarshal, slog.String(entity.Error, err.Error()), slog.Any(entity.Topic, mqxConfig.TriggerProductDelete))

				// Reject message
				err = msg.Ack(false)
				if err != nil {
					slog.ErrorContext(ctx, uerr.FailedToAcknowledgeMessage, slog.String(entity.Error, err.Error()), slog.Any(entity.Topic, mqxConfig.TriggerProductDelete))

					otelx.SetOpenTelemetryError(span, err, uerr.FailedToAcknowledgeMessage)
					return
				}

				otelx.SetOpenTelemetryError(span, err, uerr.FailedToUnmarshal)
				return
			}

			_, err = a.productApp.DeleteProduct(ctx, request)
			if err != nil {
				otelx.AddTotalErrorMQ(ctx)
				slog.ErrorContext(ctx, "failed to delete product", slog.String(entity.Error, err.Error()), slog.Any(entity.Topic, mqxConfig.TriggerProductDelete))

				otelx.SetOpenTelemetryError(span, err, "failed to delete product")
			}

			err = msg.Ack(false)
			if err != nil {
				otelx.AddTotalErrorMQ(ctx)
				slog.ErrorContext(ctx, uerr.FailedToAcknowledgeMessage, slog.String(entity.Error, err.Error()), slog.Any(entity.Topic, mqxConfig.TriggerProductDelete))

				otelx.SetOpenTelemetryError(span, err, uerr.FailedToAcknowledgeMessage)
				return
			}

			otelx.AddNumberOfMessageConsumed(ctx)

			slog.DebugContext(ctx, "Success consume message", slog.Any(entity.Topic, mqxConfig.TriggerProductDelete))
		}()
	}
}

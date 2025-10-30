package product

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) GetProductById(ctx context.Context, request *proto.GetProductByIdRequest) (response *proto.GetProductByIdResponse, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "handler:grpc:product:GetProductById")
	defer span.End()

	res, err := a.productApp.GetProductById(ctx, request.GetId())
	if err != nil {
		slog.ErrorContext(ctx, "failed to get product by id", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to get product by id")
		return nil, err
	}

	return &proto.GetProductByIdResponse{
		Product: res.ToProto(),
	}, nil
}

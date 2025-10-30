package product

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) EditProduct(ctx context.Context, request *proto.EditProductRequest) (response *proto.EditProductResponse, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "handler:grpc:product:EditProduct")
	defer span.End()

	res, err := a.productApp.EditProduct(ctx, a.editProductParams(request))
	if err != nil {
		slog.ErrorContext(ctx, "failed to edit product", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to edit product")
		return nil, err
	}

	return &proto.EditProductResponse{
		Product: res.ToProto(),
	}, nil
}

func (a adapter) editProductParams(request *proto.EditProductRequest) entity.Product {
	return entity.Product{
		Id:     request.GetId(),
		Code:   request.GetCode(),
		Name:   request.GetName(),
		Status: entity.Status(request.GetStatus()),
	}
}

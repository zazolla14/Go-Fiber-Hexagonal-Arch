package product

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) CreateProduct(ctx context.Context, request *proto.CreateProductRequest) (response *proto.CreateProductResponse, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "handler:grpc:product:CreateProduct")
	defer span.End()

	res, err := a.productApp.CreateProduct(ctx, a.createProductParams(request))
	if err != nil {
		slog.ErrorContext(ctx, "Failed to create product", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to create product")
		return nil, err
	}

	return &proto.CreateProductResponse{
		Product: res.ToProto(),
	}, nil
}

func (a adapter) createProductParams(request *proto.CreateProductRequest) entity.Product {
	return entity.Product{
		Code:   request.GetCode(),
		Name:   request.GetName(),
		Status: entity.Status(request.GetStatus()),
	}
}

package product

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) DeleteProduct(ctx context.Context, request *proto.DeleteProductRequest) (response *proto.DeleteProductResponse, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "handler:grpc:product:DeleteProduct")
	defer span.End()

	_, err = a.productApp.DeleteProduct(ctx, entity.Product{Id: request.GetId()})
	if err != nil {
		slog.ErrorContext(ctx, "failed to delete product", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to delete product")
		return nil, err
	}

	return &proto.DeleteProductResponse{
		Message: "Product deleted successfully",
	}, nil
}

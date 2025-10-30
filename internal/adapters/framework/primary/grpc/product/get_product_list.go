package product

import (
	"context"
	"log/slog"

	"github.com/samber/lo"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) GetProductList(ctx context.Context, request *proto.GetProductListRequest) (response *proto.GetProductListResponse, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "handler:grpc:product:GetProductList")
	defer span.End()

	res, pagination, err := a.productApp.GetProductList(ctx, a.getProductListParams(request))
	if err != nil {
		slog.ErrorContext(ctx, "failed to get product list", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to get product list")
		return nil, err
	}

	return &proto.GetProductListResponse{
		Products: lo.Map(res, func(product entity.Product, _ int) *proto.Product {
			return product.ToProto()
		}),
		Metadata: &proto.MetaData{
			Total:     pagination.Total,
			Limit:     pagination.Limit,
			Page:      pagination.Page,
			TotalPage: pagination.TotalPage,
		},
	}, nil
}

func (a adapter) getProductListParams(request *proto.GetProductListRequest) entity.ProductFilter {
	return entity.ProductFilter{
		Keyword:       request.Keyword,
		Status:        entity.Status(request.Status),
		SortField:     request.SortField,
		SortDirection: entity.SortDirection(request.SortDirection),
		Page:          request.Page,
		Limit:         request.Limit,
	}
}

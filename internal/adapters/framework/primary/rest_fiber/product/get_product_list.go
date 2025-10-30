package product

import (
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/model"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) GetProductList(ctx *fiber.Ctx) error {
	c, span := otelx.Tracer().Start(ctx.UserContext(), "handler:api:product:GetProductList")
	defer span.End()

	var request entity.ProductFilter
	err := ctx.QueryParser(&request)
	if err != nil {
		slog.ErrorContext(c, "failed on query parser", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed on query parser")
		return ctx.Status(http.StatusBadRequest).JSON(model.Response{
			Status:  http.StatusBadRequest,
			Message: err.Error(),
		})
	}

	response, pagination, err := a.productApp.GetProductList(c, request)
	if err != nil {
		slog.ErrorContext(c, "failed to get product list", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to get product list")
		return ctx.Status(http.StatusInternalServerError).JSON(model.Response{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		})
	}

	var resp []model.Product
	for _, res := range response {
		resp = append(resp, model.ProductDomainToModel(res))
	}

	paginationModel := model.PaginationEntityToModel(pagination)
	return ctx.Status(http.StatusOK).JSON(model.Response{
		Status: http.StatusOK,
		Data:   resp,
		Meta:   &paginationModel,
	})
}

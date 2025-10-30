package product

import (
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/model"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) GetProductById(ctx *fiber.Ctx) error {
	c, span := otelx.Tracer().Start(ctx.UserContext(), "handler:api:product:GetProductById")
	defer span.End()

	slog.InfoContext(c, "delete product", slog.Any("Context", ctx))

	response, err := a.productApp.GetProductById(c, ctx.Params("id"))
	if err != nil {
		slog.ErrorContext(c, "failed to get product by id", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to get product by id")
		return ctx.Status(http.StatusInternalServerError).JSON(model.Response{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(model.Response{
		Status: http.StatusOK,
		Data:   model.ProductDomainToModel(response),
	})
}

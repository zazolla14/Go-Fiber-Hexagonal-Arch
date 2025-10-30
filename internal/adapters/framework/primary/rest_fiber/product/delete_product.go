package product

import (
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/model"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) DeleteProduct(ctx *fiber.Ctx) error {
	c, span := otelx.Tracer().Start(ctx.UserContext(), "handler:api:product:DeleteProduct")
	defer span.End()

	slog.InfoContext(c, "delete product", slog.Any("Context", ctx))

	// get user data
	var user entity.User
	if ctx.UserContext().Value(entity.ContextUser) != nil {
		user = ctx.UserContext().Value(entity.ContextUser).(entity.User)
	}

	response, err := a.productApp.DeleteProduct(c, entity.Product{
		Id:        ctx.Params("id"),
		UpdatedBy: user.Id,
		DeletedBy: user.Id,
	})
	if err != nil {
		slog.ErrorContext(c, "failed to delete product", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to delete product")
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

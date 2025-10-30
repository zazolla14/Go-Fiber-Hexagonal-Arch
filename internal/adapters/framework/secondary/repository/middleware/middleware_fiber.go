package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/model"
	uerr "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/util/error"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (client *middleware) MiddlewareFiber(c *fiber.Ctx) error {
	ctx, span := otelx.Tracer().Start(c.UserContext(), "fiber:MiddlewareFiber")
	defer span.End()

	authHeader := c.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")
	token = strings.TrimSpace(token)

	userData, err := client.accountCenter.TokenDecode(ctx, token)
	if err != nil {
		slog.ErrorContext(ctx, uerr.FailedToDecodeToken, slog.String("error", err.Error()))
		otelx.SetOpenTelemetryError(span, err, uerr.FailedToDecodeToken)
		return c.Status(http.StatusUnauthorized).JSON(model.Response{
			Status:  http.StatusUnauthorized,
			Message: "Unauthorized: " + err.Error(),
		})
	}

	// Set both user data and raw token in context
	newCtx := context.WithValue(c.UserContext(), entity.ContextUser, userData)
	newCtx = context.WithValue(newCtx, entity.ContextTokenUser, authHeader)
	c.SetUserContext(newCtx)

	return c.Next()
}

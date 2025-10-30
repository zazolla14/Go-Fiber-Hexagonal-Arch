package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/model"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/rest"
	uerr "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/util/error"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type AuthMiddleware struct {
	handler       GatewayHandler
	accountCenter rest.AccountCenterInterface
}

func NewAuthMiddleware(accountCenter rest.AccountCenterInterface) GatewayDecorator {
	return func(handler GatewayHandler) GatewayHandler {
		t := &AuthMiddleware{
			accountCenter: accountCenter,
			handler:       handler,
		}

		return t.handle
	}
}
func (t *AuthMiddleware) handle(w http.ResponseWriter, r *http.Request, params map[string]string) error {
	ctx := r.Context()
	spanName := r.URL.Path

	tr := otel.GetTracerProvider().Tracer("")
	ctx, span := tr.Start(ctx, spanName)
	defer span.End()

	span.SetAttributes(attribute.String("http.method", r.Method))

	token := r.Header.Get("Authorization")
	token = strings.TrimPrefix(token, "Bearer ")

	userData, err := t.accountCenter.TokenDecode(ctx, token)
	if err != nil {
		slog.ErrorContext(ctx, uerr.FailedToDecodeToken, slog.String("error", err.Error()))
		otelx.SetOpenTelemetryError(span, err, uerr.FailedToDecodeToken)
		w.WriteHeader(http.StatusUnauthorized)
		w.Write(model.Response{
			Status:  http.StatusUnauthorized,
			Message: err.Error(),
		}.Marshal())
		return err
	}

	ctx = context.WithValue(ctx, entity.ContextUser, userData)

	if r.Header.Get("Content-Type") != "" {
		w.Header().Add("Content-Type", r.Header.Get("Content-Type"))
	} else {
		w.Header().Add("Content-Type", "application/json")
	}

	return t.handler(w, r.WithContext(ctx), params)
}

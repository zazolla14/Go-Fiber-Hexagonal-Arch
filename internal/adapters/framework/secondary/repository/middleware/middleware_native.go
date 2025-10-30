package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/model"
	uerr "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/util/error"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

func (client *middleware) MiddlewareNative(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		spanName := r.URL.Path
		tr := otel.GetTracerProvider().Tracer("")
		ctx, span := tr.Start(ctx, spanName)
		defer span.End()

		span.SetAttributes(attribute.String("http.method", r.Method))

		token := r.Header.Get("Authorization")
		token = strings.TrimPrefix(token, "Bearer ")

		userData, err := client.accountCenter.TokenDecode(ctx, token)
		if err != nil {
			slog.ErrorContext(ctx, uerr.FailedToDecodeToken, slog.String("error", err.Error()))
			otelx.SetOpenTelemetryError(span, err, uerr.FailedToDecodeToken)
			w.WriteHeader(http.StatusUnauthorized)
			w.Write(model.Response{
				Status:  http.StatusUnauthorized,
				Message: err.Error(),
			}.Marshal())
			return
		}

		ctx = context.WithValue(ctx, entity.ContextUser, userData)

		if r.Header.Get("Content-Type") != "" {
			w.Header().Add("Content-Type", r.Header.Get("Content-Type"))
		} else {
			w.Header().Add("Content-Type", "application/json")
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

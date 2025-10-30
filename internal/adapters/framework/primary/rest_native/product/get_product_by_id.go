package product

import (
	"log/slog"
	"net/http"
	"strings"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/model"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) GetProductById(w http.ResponseWriter, r *http.Request) {
	ctx, span := otelx.Tracer().Start(r.Context(), "handler:api:product:GetProductById")
	defer span.End()

	path := strings.Split(r.URL.Path, "/")
	if len(path) < 3 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write(model.Response{
			Status:  http.StatusBadRequest,
			Message: "invalid params",
		}.Marshal())
	}
	id := path[3]

	response, err := a.productApp.GetProductById(ctx, id)
	if err != nil {
		slog.ErrorContext(ctx, "failed to get product by id", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to get product by id")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(model.Response{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}.Marshal())
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(model.Response{
		Status: http.StatusOK,
		Data:   model.ProductDomainToModel(response),
	}.Marshal())
}

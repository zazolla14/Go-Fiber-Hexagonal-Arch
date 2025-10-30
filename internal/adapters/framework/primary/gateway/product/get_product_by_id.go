package product

import (
	"log/slog"
	"net/http"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/model"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) GetProductById(w http.ResponseWriter, r *http.Request, params map[string]string) error {
	ctx, span := otelx.Tracer().Start(r.Context(), "handler:api:product:GetProductById")
	defer span.End()

	id := params["id"]
	response, err := a.productApp.GetProductByIdFromRPC(ctx, id) // For testing purposes, we use the RPC call directly
	if err != nil {
		slog.ErrorContext(ctx, "failed to get product by id", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to get product by id")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(model.Response{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}.Marshal())
		return err
	}

	w.WriteHeader(http.StatusOK)
	w.Write(model.Response{
		Status: http.StatusOK,
		Data:   model.ProductDomainToModel(*response),
	}.Marshal())

	return nil
}

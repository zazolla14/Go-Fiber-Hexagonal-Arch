package product

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/model"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) CreateProduct(w http.ResponseWriter, r *http.Request, params map[string]string) error {
	ctx, span := otelx.Tracer().Start(r.Context(), "handler:api:product:CreateProduct")
	defer span.End()

	// get user data
	var user entity.User
	if r.Context().Value(entity.ContextUser) != nil {
		user = r.Context().Value(entity.ContextUser).(entity.User)
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		slog.ErrorContext(ctx, "failed to read body", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to read body")
		w.WriteHeader(http.StatusBadRequest)
		w.Write(model.Response{
			Status:  http.StatusBadRequest,
			Message: err.Error(),
		}.Marshal())
		return err
	}

	var request model.Product
	err = json.Unmarshal(body, &request)
	if err != nil {
		slog.ErrorContext(ctx, "failed to unmarshal body", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to unmarshal body")
		w.WriteHeader(http.StatusBadRequest)
		w.Write(model.Response{
			Status:  http.StatusBadRequest,
			Message: err.Error(),
		}.Marshal())
		return err
	}
	request.CreatedBy = user.Id
	request.UpdatedBy = user.Id

	response, err := a.productApp.CreateProduct(ctx, request.ToDomain())
	if err != nil {
		slog.ErrorContext(ctx, "failed to create product", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to create product")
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
		Data:   model.ProductDomainToModel(response),
	}.Marshal())

	return nil
}

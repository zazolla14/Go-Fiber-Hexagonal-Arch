package product

import (
	"log/slog"
	"net/http"
	"strings"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/model"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) DeleteProduct(w http.ResponseWriter, r *http.Request, params map[string]string) error {
	ctx, span := otelx.Tracer().Start(r.Context(), "handler:api:product:DeleteProduct")
	defer span.End()

	// get user data
	var user entity.User
	if r.Context().Value(entity.ContextUser) != nil {
		user = r.Context().Value(entity.ContextUser).(entity.User)
	}

	path := strings.Split(r.URL.Path, "/")
	if len(path) < 3 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write(model.Response{
			Status:  http.StatusBadRequest,
			Message: "invalid params",
		}.Marshal())
	}
	id := path[3]

	response, err := a.productApp.DeleteProduct(ctx, entity.Product{
		Id:        id,
		UpdatedBy: user.Id,
		DeletedBy: user.Id,
	})
	if err != nil {
		slog.ErrorContext(ctx, "failed to delete product", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to delete product")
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

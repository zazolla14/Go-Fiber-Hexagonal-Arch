package product

import (
	"log/slog"
	"net/http"
	"net/url"
	"strconv"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/model"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (a adapter) GetProductList(w http.ResponseWriter, r *http.Request, params map[string]string) error {
	ctx, span := otelx.Tracer().Start(r.Context(), "handler:api:product:GetProductList")
	defer span.End()

	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write(model.Response{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}.Marshal())
		return err
	}

	page, _ := strconv.ParseInt(values.Get("page"), 10, 64)
	limit, _ := strconv.ParseInt(values.Get("limit"), 10, 64)

	response, pagination, err := a.productApp.GetProductList(ctx, entity.ProductFilter{
		Keyword:       values.Get("keyword"),
		Status:        entity.Status(values.Get("status")),
		SortField:     values.Get("sort_field"),
		SortDirection: entity.SortDirection(values.Get("sort_direction")),
		Page:          page,
		Limit:         limit,
	})
	if err != nil {
		slog.ErrorContext(ctx, "failed to get product list", slog.String(entity.Error, err.Error()))
		otelx.SetOpenTelemetryError(span, err, "failed to get product list")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(model.Response{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}.Marshal())
		return err
	}

	var resp []model.Product
	for _, res := range response {
		resp = append(resp, model.ProductDomainToModel(res))
	}

	paginationModel := model.PaginationEntityToModel(pagination)
	w.WriteHeader(http.StatusOK)
	w.Write(model.Response{
		Status: http.StatusOK,
		Data:   resp,
		Meta:   &paginationModel,
	}.Marshal())

	return nil
}

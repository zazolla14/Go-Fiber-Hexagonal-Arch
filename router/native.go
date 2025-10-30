package router

import (
	"fmt"
	"log/slog"
	"net/http"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/model"
	mware "gitlab.edot.id/edot/core-api/go-lib/middleware"
)

func (client *router) RunNative() error {
	mux := http.NewServeMux()

	//* health check
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(model.Response{
			Status: http.StatusOK,
		}.Marshal())
	}))

	v1 := "v1"
	products := "products"

	mux.Handle("/"+products+"/"+v1+"/"+"bulk", mware.MiddlewareCorsNative(client.middleware.MiddlewareNative(http.HandlerFunc(client.productsBulkHandler))))
	mux.Handle("/"+products+"/"+v1, mware.MiddlewareCorsNative(client.middleware.MiddlewareNative(http.HandlerFunc(client.productsHandler))))
	mux.Handle("/"+products+"/"+v1+"/", mware.MiddlewareCorsNative(client.middleware.MiddlewareNative(http.HandlerFunc(client.productsIDHandler))))

	err := http.ListenAndServe(fmt.Sprintf(":%d", client.restNativePort), mux)
	if err != nil {
		slog.ErrorContext(client.ctx, "Failed to ListenAndServe", slog.String(entity.Error, err.Error()))
		return err
	}
	return nil
}

func (client *router) productsHandler(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "productsHandler", slog.String("r.Method", r.Method), slog.String("r.URL", fmt.Sprintf("%+v", r.URL)))
	switch r.Method {
	case http.MethodPost:
		client.productNative.CreateProduct(w, r)
		return
	case http.MethodGet:
		client.productNative.GetProductList(w, r)
		return
	}
}
func (client *router) productsIDHandler(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "productsIDHandler", slog.String("r.Method", r.Method), slog.String("r.URL", fmt.Sprintf("%+v", r.URL)))
	switch r.Method {
	case http.MethodPut:
		client.productNative.EditProduct(w, r)
		return
	case http.MethodDelete:
		client.productNative.DeleteProduct(w, r)
		return
	case http.MethodGet:
		client.productNative.GetProductById(w, r)
		return
	}
}

func (client *router) productsBulkHandler(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "productsHandler", slog.String("r.Method", r.Method), slog.String("r.URL", fmt.Sprintf("%+v", r.URL)))
	switch r.Method {
	case http.MethodPost:
		client.productNative.BulkCreateProduct(w, r)
		return
	}
}

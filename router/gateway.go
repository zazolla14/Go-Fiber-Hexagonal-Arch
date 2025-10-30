package router

import (
	"fmt"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/gateway/product"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/model"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/middleware"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/app"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/rest"
)

type ServerConfig struct {
	AccountCenter rest.AccountCenterInterface
	ProductApp    app.ProductInterface
}

func (client *router) RegisterRESTHandler(mux *runtime.ServeMux, config ServerConfig) error {
	var (
		productHandler = product.NewProductGatewayHandler(config.ProductApp)
	)

	decorators := []middleware.GatewayDecorator{
		middleware.NewAuthMiddleware(config.AccountCenter),
		middleware.NewCORSMiddleware(),
	}

	var (
		identityTag    = "{id}"
		productsV1Path = "/v1/products"

		listProductEndpoint       = productsV1Path
		createProductEndpoint     = productsV1Path
		getProductByIdEndpoint    = fmt.Sprintf("%s/%s", productsV1Path, identityTag)
		editProductEndpoint       = fmt.Sprintf("%s/%s", productsV1Path, identityTag)
		deleteProductEndpoint     = fmt.Sprintf("%s/%s", productsV1Path, identityTag)
		bulkCreateProductEndpoint = fmt.Sprintf("%s/bulk", productsV1Path)
	)

	if err := registerHandlers(mux, http.MethodGet, listProductEndpoint, productHandler.GetProductList, decorators); err != nil {
		return err
	}
	if err := registerHandlers(mux, http.MethodPost, createProductEndpoint, productHandler.CreateProduct, decorators); err != nil {
		return err
	}
	if err := registerHandlers(mux, http.MethodGet, getProductByIdEndpoint, productHandler.GetProductById, decorators); err != nil {
		return err
	}
	if err := registerHandlers(mux, http.MethodPut, editProductEndpoint, productHandler.EditProduct, decorators); err != nil {
		return err
	}
	if err := registerHandlers(mux, http.MethodDelete, deleteProductEndpoint, productHandler.DeleteProduct, decorators); err != nil {
		return err
	}
	if err := registerHandlers(mux, http.MethodPost, bulkCreateProductEndpoint, productHandler.BulkCreateProduct, decorators); err != nil {
		return err
	}

	// health check
	client.RegisterRESTHealthCheck(mux, "/")

	return nil
}

func registerHandlers(mux *runtime.ServeMux, method, path string, handle middleware.GatewayHandler, decorators []middleware.GatewayDecorator) error {
	gatewayHandler := middleware.GatewayHandlerFunc(middleware.ApplyGatewayDecorators(handle, decorators...))
	return mux.HandlePath(method, path, gatewayHandler)
}

func (client *router) RegisterRESTHealthCheck(mux *runtime.ServeMux, path string) {
	mux.HandlePath(http.MethodGet, path, func(w http.ResponseWriter, r *http.Request, pathParams map[string]string) {
		w.WriteHeader(http.StatusOK)
		w.Write(model.Response{
			Status: http.StatusOK,
		}.Marshal())
	})
}

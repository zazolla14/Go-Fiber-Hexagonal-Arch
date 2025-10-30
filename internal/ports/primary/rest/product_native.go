package rest

import (
	"net/http"
)

// ProductHandler  an interface with operations to be implemented by a specific handler, ie http, gRCP
type ProductNativeHandlerInterface interface {
	CreateProduct(http.ResponseWriter, *http.Request)
	EditProduct(http.ResponseWriter, *http.Request)
	DeleteProduct(http.ResponseWriter, *http.Request)
	GetProductById(http.ResponseWriter, *http.Request)
	GetProductList(http.ResponseWriter, *http.Request)
	BulkCreateProduct(http.ResponseWriter, *http.Request)
}

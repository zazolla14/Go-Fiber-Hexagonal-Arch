package gateway

import (
	"net/http"
)

// ProductGatewayHandlerInterface defines the methods for handling product-related HTTP requests.
type ProductGatewayHandlerInterface interface {
	CreateProduct(http.ResponseWriter, *http.Request, map[string]string) error
	EditProduct(http.ResponseWriter, *http.Request, map[string]string) error
	DeleteProduct(http.ResponseWriter, *http.Request, map[string]string) error
	GetProductById(http.ResponseWriter, *http.Request, map[string]string) error
	GetProductList(http.ResponseWriter, *http.Request, map[string]string) error
	BulkCreateProduct(http.ResponseWriter, *http.Request, map[string]string) error
}

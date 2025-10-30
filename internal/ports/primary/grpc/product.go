package grpc

import (
	"context"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto"
)

// ProductHandler  an interface with operations to be implemented by a specific handler, ie http, gRCP
type ProductGRPCHandlerInterface interface {
	Run() error
	CreateProduct(context.Context, *proto.CreateProductRequest) (*proto.CreateProductResponse, error)
	EditProduct(context.Context, *proto.EditProductRequest) (*proto.EditProductResponse, error)
	DeleteProduct(context.Context, *proto.DeleteProductRequest) (*proto.DeleteProductResponse, error)
	GetProductById(context.Context, *proto.GetProductByIdRequest) (*proto.GetProductByIdResponse, error)
	GetProductList(context.Context, *proto.GetProductListRequest) (*proto.GetProductListResponse, error)
}

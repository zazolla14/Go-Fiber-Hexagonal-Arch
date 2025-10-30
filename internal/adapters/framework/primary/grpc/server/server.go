package server

import (
	"google.golang.org/grpc"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/grpc/product"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/app"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto"
)

type ServerConfig struct {
	ProductApp app.ProductInterface
}

func RegisterRPCServer(grpcServer *grpc.Server, config ServerConfig) {
	var (
		productGrpcHandler = product.NewProductService(config.ProductApp)
	)

	proto.RegisterProductServiceServer(grpcServer, productGrpcHandler)
}

package product

import (
	"log/slog"

	grpcPort "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/grpc"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto"
	"gitlab.edot.id/edot/core-api/sdk/sdk-grpc-go/grpcx"
	"gitlab.edot.id/edot/core-api/sdk/sdk-grpc-go/interceptor"
	"google.golang.org/grpc"
)

type Adapter struct {
	ProductServiceClient proto.ProductServiceClient
	ClientConn           *grpc.ClientConn
}

// NewSalesGrpcClient returns a new gRPC client for the store service.
func NewProductGrpcClient(address string, logger *slog.Logger) grpcPort.ProductGrpcInterface {
	var err error
	adapter := &Adapter{}

	// Set up a connection to the gRPC server.
	adapter.ClientConn, err = grpcx.Dial(
		address,
		interceptor.NewClientInterceptorBuilder().
			WithLogger(logger).
			Build(),
		grpcx.WithLoadBalancer(grpcx.LBPolicyRoundRobin),
	)
	if err != nil {
		panic(err)
	}

	adapter.ProductServiceClient = proto.NewProductServiceClient(adapter.ClientConn)

	return adapter
}

package product

import (
	"context"
	"log/slog"
	"net"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/app"
	grpcPort "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/primary/grpc"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

type adapter struct {
	ctx        context.Context
	address    string
	productApp app.ProductInterface
}

type Config struct {
	Address    string
	ProductApp app.ProductInterface
}

// NewProductService
func NewProductService(productApp app.ProductInterface) grpcPort.ProductGRPCHandlerInterface {
	return &adapter{
		productApp: productApp,
	}
}

// Deprecated: Use NewProductService instead
// NewHandler  New handler instantiates a http handler for our product service
func NewProductGRPCHandler(ctx context.Context, config Config) grpcPort.ProductGRPCHandlerInterface {
	return &adapter{
		ctx:        ctx,
		address:    config.Address,
		productApp: config.ProductApp,
	}
}

func (a *adapter) Run() error {
	// Initialize net listener
	listen, err := net.Listen("tcp", a.address)
	if err != nil {
		slog.ErrorContext(a.ctx, "Failed to listen on port", slog.String("address", a.address), slog.String(entity.Error, err.Error()))
		return err
	}

	// Initialize grpc server
	grpcServer := grpc.NewServer(grpc.StatsHandler(otelgrpc.NewServerHandler()))
	proto.RegisterProductServiceServer(grpcServer, a)
	slog.InfoContext(a.ctx, "grpc server running ", slog.String("address", a.address))

	// Run grpc server
	if err := grpcServer.Serve(listen); err != nil {
		slog.WarnContext(a.ctx, "Failed to serve grpc server", slog.String(entity.Error, err.Error()))
		return err
	}

	slog.InfoContext(a.ctx, "grpc server stopped")
	return nil
}

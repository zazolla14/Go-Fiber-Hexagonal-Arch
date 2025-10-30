package main

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/config"
	"google.golang.org/grpc"
)

func main() {
	grpcServer, err := config.NewGRPCServer()
	defer grpcServer.Stop()
	if err != nil {
		panic(err)
	}

	lis, err := net.Listen("tcp", grpcServer.RPCHost)
	if err != nil {
		panic(fmt.Errorf("failed to listen: %w", err))
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func(gs *grpc.Server, lis net.Listener) {
		slog.Info(fmt.Sprintf("gRPC Server is available at %s\n", grpcServer.RPCHost))
		if err := gs.Serve(lis); err != nil {
			panic(err)
		}
	}(grpcServer.Server, lis)

	<-sigChan
	slog.Info("Shutting down the GRPC Server...")
}

package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/config"
)

func main() {
	gatewayServer, err := config.NewGatewayServer()
	defer gatewayServer.Stop()
	if err != nil {
		panic(fmt.Errorf("failed to create new gateway: %w", err))
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func(server *http.Server) {
		slog.Info(fmt.Sprintf("Starting REST Server on: %v", gatewayServer.RESTHost))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(fmt.Errorf("failed to start REST server: %w", err))
		}
	}(gatewayServer.Server)

	<-sigChan
	slog.Info("Shutting down the Gateway Server...")
}

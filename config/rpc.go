package config

import (
	"context"
	"fmt"
	"log/slog"

	productApp "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/app/product"
	productCore "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/product"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/grpc/server"
	productCache "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/cache/product"
	productDB "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/db/product"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/event"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/infrastructure"
	"gitlab.edot.id/edot/core-api/sdk/sdk-grpc-go/grpcx"
	"gitlab.edot.id/edot/core-api/sdk/sdk-grpc-go/interceptor"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

type GRPCServer struct {
	Server  *grpc.Server
	RPCHost string

	ctx          context.Context
	health       *health.Server
	mongo        *infrastructure.AdapterMongo
	redis        *infrastructure.AdapterRedis
	otelShutdown func(context.Context) error
}

func (gr GRPCServer) Stop() {
	if gr.health != nil {
		gr.health.Shutdown()
	}
	if gr.Server != nil {
		gr.Server.GracefulStop()
	}

	if gr.mongo != nil {
		gr.mongo.Disconnect()
	}
	if gr.redis != nil {
		gr.redis.Disconnect()
	}

	if gr.otelShutdown != nil {
		if err := gr.otelShutdown(gr.ctx); err != nil {
			slog.Error("Failed to shutdown OpenTelemetry", err)
		}
	}

	slog.Info("grpc Server gracefully stopped")
}

func NewGRPCServer() (*GRPCServer, error) {
	s := &GRPCServer{}
	s.ctx = context.Background()

	config, err := LoadConfig()
	if err != nil {
		return s, err
	}

	logger := loadLogger(config)

	// Init infrastructure
	s.mongo = loadMongoDB(s.ctx, config)
	s.redis = loadRedis(s.ctx, config)
	loadMqx(s.ctx, config)
	loadEmx(s.ctx, s.mongo.Client)
	otelShutdown, infrastructureOtel := loadOtel(
		s.ctx,
		config,
		otelx.WithRedis(s.redis.Client),
		otelx.WithMongoDB(s.mongo.Client),
	)
	s.otelShutdown = otelShutdown
	infrastructureOtel.RunMetrics(s.ctx)

	// Init Secondary Adapter
	var (
		productDB = productDB.NewProductDB(productDB.Config{
			Client:     s.mongo.Client,
			DBName:     config.DB.Name,
			Collection: config.DB.ProductCollection,
		})
		productCache = productCache.NewProductCache(productCache.Config{
			Client: s.redis.Client,
		})
		eventRepository = event.NewEvent(event.Config{})
	)

	// Init Core Business Logic
	var (
		productCore = productCore.NewProduct(productCore.Config{
			DB:    productDB,
			Cache: productCache,
			Event: eventRepository,
		})
	)

	// Init Application
	var (
		productApp = productApp.NewProduct(productApp.Config{
			DB:    productDB,
			Cache: productCache,
			Core:  productCore,
		})
	)

	// Init Primary Adapter
	s.RPCHost = fmt.Sprintf(":%d", config.App.GrpcPort)
	s.Server = grpcx.NewServer(interceptor.NewServerInterceptorBuilder().WithLogger(logger).Build())
	s.health = health.NewServer()
	grpc_health_v1.RegisterHealthServer(s.Server, s.health)

	server.RegisterRPCServer(s.Server, server.ServerConfig{
		ProductApp: productApp,
	})

	return s, nil
}

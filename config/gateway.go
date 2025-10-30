package config

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	productApp "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/app/product"
	productCore "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/product"
	productCache "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/cache/product"
	productDB "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/db/product"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/event"
	productGrpcClient "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/grpc/product"
	accountcenter "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/rest/account-center"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/infrastructure"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/router"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

type GatewayServer struct {
	Server   *http.Server
	RESTHost string

	ctx          context.Context
	mongo        *infrastructure.AdapterMongo
	redis        *infrastructure.AdapterRedis
	otelShutdown func(context.Context) error
}

func (r GatewayServer) Stop() {
	if r.Server != nil {
		r.Server.Shutdown(r.ctx)
	}

	if r.mongo != nil {
		r.mongo.Disconnect()
	}
	if r.redis != nil {
		r.redis.Disconnect()
	}

	if r.otelShutdown != nil {
		if err := r.otelShutdown(r.ctx); err != nil {
			slog.Error("Failed to shutdown OpenTelemetry", err)
		}
	}

	slog.Info("REST dependency stopped")
}

func NewGatewayServer() (*GatewayServer, error) {
	s := &GatewayServer{}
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
	accountCenterRepository, err := accountcenter.NewAccountCenterRepository(
		s.ctx,
		accountcenter.Config{
			Host:         config.AccountCenter.Host,
			ClientId:     config.AccountCenter.ClientId,
			ClientSecret: config.AccountCenter.ClientSecret,
			Env:          config.AccountCenter.Env,
		},
	)
	if err != nil {
		return s, err
	}
	var (
		productDB = productDB.NewProductDB(productDB.Config{
			Client:     s.mongo.Client,
			DBName:     config.DB.Name,
			Collection: config.DB.ProductCollection,
		})
		productCache = productCache.NewProductCache(productCache.Config{
			Client: s.redis.Client,
		})
		eventRepository   = event.NewEvent(event.Config{})
		productGrpcClient = productGrpcClient.NewProductGrpcClient(config.Grpc.ProductHost, logger)
	)

	// Init Core Business Logic
	var (
		productCore = productCore.NewProduct(productCore.Config{
			DB:            productDB,
			Cache:         productCache,
			Event:         eventRepository,
			ProductClient: productGrpcClient,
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
	s.RESTHost = fmt.Sprintf(":%d", config.App.RestNativePort)
	httpRouter := router.NewHTTPRouter(s.ctx, router.Config{})
	mux := httpRouter.NewServeMux()
	httpRouter.RegisterRESTHandler(mux, router.ServerConfig{
		AccountCenter: accountCenterRepository,
		ProductApp:    productApp,
	})
	s.Server = &http.Server{
		Addr:    s.RESTHost,
		Handler: mux,
	}

	return s, nil
}

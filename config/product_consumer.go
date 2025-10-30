package config

import (
	"context"
	"log/slog"

	productApp "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/app/product"
	productCore "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/product"
	productMQHandler "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/mq/product"
	productCache "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/cache/product"
	productDB "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/db/product"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/event"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/infrastructure"
	mqPort "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/primary/mq"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"google.golang.org/grpc/health"
)

type ProductConsumer struct {
	ProductMQHandler mqPort.ProductMQHandlerInterface

	ctx          context.Context
	health       *health.Server
	mongo        *infrastructure.AdapterMongo
	redis        *infrastructure.AdapterRedis
	otelShutdown func(context.Context) error
}

func (c ProductConsumer) Stop() {
	if c.mongo != nil {
		c.mongo.Disconnect()
	}
	if c.redis != nil {
		c.redis.Disconnect()
	}

	if c.otelShutdown != nil {
		if err := c.otelShutdown(c.ctx); err != nil {
			slog.Error("Failed to shutdown OpenTelemetry", err)
		}
	}

	slog.Info("Consumer gracefully stopped")
}

func NewProductConsumer() (*ProductConsumer, error) {
	c := &ProductConsumer{}
	c.ctx = context.Background()

	config, err := LoadConfig()
	if err != nil {
		return c, err
	}

	_ = loadLogger(config)

	// Init infrastructure
	c.mongo = loadMongoDB(c.ctx, config)
	c.redis = loadRedis(c.ctx, config)
	loadMqx(c.ctx, config)
	loadEmx(c.ctx, c.mongo.Client)
	otelShutdown, infrastructureOtel := loadOtel(
		c.ctx,
		config,
		otelx.WithRedis(c.redis.Client),
		otelx.WithMongoDB(c.mongo.Client),
	)
	c.otelShutdown = otelShutdown
	infrastructureOtel.RunMetrics(c.ctx)

	// Init Secondary Adapter
	var (
		productDB = productDB.NewProductDB(productDB.Config{
			Client:     c.mongo.Client,
			DBName:     config.DB.Name,
			Collection: config.DB.ProductCollection,
		})
		productCache = productCache.NewProductCache(productCache.Config{
			Client: c.redis.Client,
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
	c.ProductMQHandler = productMQHandler.NewProductMQHandler(c.ctx, productMQHandler.Config{
		Ctx:                     c.ctx,
		ProductApp:              productApp,
		CreateProductWorker:     config.Rabbit.CreateProductWorker,
		EditProductWorker:       config.Rabbit.EditProductWorker,
		DeleteProductWorker:     config.Rabbit.DeleteProductWorker,
		BulkCreateProductWorker: config.Rabbit.BulkCreateProductWorker,
	})

	return c, nil
}

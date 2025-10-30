package config

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/infrastructure"
	"gitlab.edot.id/edot/core-api/sdk/sdk-event-manager-go/emx"
	mqxConfig "gitlab.edot.id/edot/core-api/sdk/sdk-mq-go/config"
	"gitlab.edot.id/edot/core-api/sdk/sdk-mq-go/mqx"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"go.mongodb.org/mongo-driver/mongo"
)

func loadLogger(config Config) *slog.Logger {
	logHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.Level(config.App.LogLevel),
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			return a
		},
	}).WithAttrs([]slog.Attr{
		slog.String("service", config.App.Name),
		slog.String("with-release", config.App.Version),
	})
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	return logger
}

func loadMongoDB(ctx context.Context, config Config) *infrastructure.AdapterMongo {
	mongo := infrastructure.NewMongo(ctx, infrastructure.MongoConfig{
		Protocol:        config.DB.Protocol,
		Address:         config.DB.Address,
		Name:            config.DB.Name,
		Username:        config.DB.Username,
		Password:        config.DB.Password,
		MaxConnOpen:     config.DB.MaxConnOpen,
		MaxConnIdle:     config.DB.MaxConnIdle,
		MaxConnLifetime: config.DB.MaxConnLifetime,
		Option:          config.DB.Option,
	})
	if err := mongo.Connect(); err != nil {
		panic(fmt.Sprintf("Failed to connect MongoDB: %v", err))
	}

	return mongo
}

func loadMqx(ctx context.Context, config Config) error {
	connectionUrlMQ := fmt.Sprintf("%s://%s:%s@%s:%d", config.Rabbit.Protocol, config.Rabbit.Username, config.Rabbit.Password, config.Rabbit.Host, config.Rabbit.Port)
	return mqx.Init(ctx, connectionUrlMQ, config.App.Name, true, 100, nil, mqxConfig.Esuite)
}

func loadEmx(ctx context.Context, mongoClient *mongo.Client) error {
	return emx.Init(ctx, mongoClient)
}

func loadRedis(ctx context.Context, config Config) *infrastructure.AdapterRedis {
	redis := infrastructure.NewRedis(ctx, infrastructure.RedisConfig{
		Db:        config.Redis.Db,
		Host:      config.Redis.Host,
		Port:      config.Redis.Port,
		Username:  config.Redis.Username,
		Password:  config.Redis.Password,
		EnableTLS: config.Redis.EnableTLS,
	})
	if err := redis.Connect(); err != nil {
		panic(fmt.Sprintf("Failed to connect Redis: %v", err))
	}

	return redis
}

func loadOtel(ctx context.Context, config Config, opts ...otelx.FuncOpts) (func(context.Context) error, *otelx.Infrastructure) {
	otelShutdown, infrastructureOtel, err := otelx.Init(
		ctx,
		otelx.OtelConfig{
			Host:           config.Otel.Host,
			Port:           config.Otel.Port,
			ServiceName:    config.App.Name,
			ServiceVersion: config.App.Version,
			Environment:    config.App.Env,
		},
		opts...,
	)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize OpenTelemetry: %v", err))
	}

	return otelShutdown, infrastructureOtel
}

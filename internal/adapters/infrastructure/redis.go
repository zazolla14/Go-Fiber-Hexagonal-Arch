package infrastructure

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type AdapterRedis struct {
	ctx           context.Context
	Client        *redis.Client
	connectionURL string
	config        RedisConfig
}

type RedisConfig struct {
	Db        int
	Host      string
	Port      int
	Username  string
	Password  string
	EnableTLS bool
}

func NewRedis(ctx context.Context, config RedisConfig) *AdapterRedis {
	return &AdapterRedis{
		ctx:           ctx,
		connectionURL: fmt.Sprintf("%s:%d", config.Host, config.Port),
		config:        config,
	}
}

func (a *AdapterRedis) Connect() error {
	var tlsConfig *tls.Config
	if a.config.EnableTLS {
		tlsConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}

	client := redis.NewClient(&redis.Options{
		Addr:      a.connectionURL,
		Username:  a.config.Username,
		Password:  a.config.Password,
		DB:        a.config.Db,
		TLSConfig: tlsConfig,
	})
	slog.InfoContext(a.ctx, "Redis connected", slog.String(
		"connected to", a.connectionURL,
	))
	if err := redisotel.InstrumentTracing(client); err != nil {
		return err
	}
	a.Client = client

	return nil
}

func (a *AdapterRedis) Disconnect() {
	err := a.Client.Close()
	if err != nil {
		slog.ErrorContext(a.ctx, "Failed to disconnect to Redis", slog.String("connection", a.connectionURL), slog.String(entity.Error, err.Error()))
	}
}

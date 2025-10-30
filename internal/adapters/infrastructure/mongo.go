package infrastructure

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.opentelemetry.io/contrib/instrumentation/go.mongodb.org/mongo-driver/mongo/otelmongo"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type AdapterMongo struct {
	ctx           context.Context
	connectionURL string
	Client        *mongo.Client
	config        MongoConfig
}

type MongoConfig struct {
	Protocol        string
	Address         string
	Name            string
	Username        string
	Password        string
	MaxConnOpen     int
	MaxConnIdle     int
	MaxConnLifetime time.Duration
	Option          string
}

func NewMongo(ctx context.Context, config MongoConfig) *AdapterMongo {
	return &AdapterMongo{
		ctx:           ctx,
		connectionURL: fmt.Sprintf("%s://%s:%s@%s/%s", config.Protocol, config.Username, config.Password, config.Address, config.Option),
		config:        config,
	}
}

func (a *AdapterMongo) Connect() error {
	clientOptions := options.Client().
		ApplyURI(a.connectionURL)

	clientOptions.Monitor = otelmongo.NewMonitor()

	client, err := mongo.Connect(a.ctx, clientOptions)
	if err != nil {
		slog.ErrorContext(a.ctx, "Failed to connect to MongoDB", slog.String("connection", a.connectionURL), slog.String(entity.Error, err.Error()))
		return err
	}

	// ping
	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Second)
	defer cancel()
	err = client.Ping(ctx, nil)
	if err != nil {
		slog.ErrorContext(a.ctx, "Failed to ping MongoDB", slog.String("connection", a.connectionURL), slog.String(entity.Error, err.Error()))
		return err
	}

	slog.InfoContext(a.ctx, "MongoDB connected", slog.String(
		"connected to", a.connectionURL,
	))
	a.Client = client

	return nil
}

func (a *AdapterMongo) Disconnect() {
	err := a.Client.Disconnect(a.ctx)
	if err != nil {
		slog.ErrorContext(a.ctx, "Failed to disconnect to MongoDB", slog.String("connection", a.connectionURL), slog.String(entity.Error, err.Error()))
	}
}

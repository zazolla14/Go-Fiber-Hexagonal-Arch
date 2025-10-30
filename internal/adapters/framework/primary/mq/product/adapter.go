package product

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/app"
	mqPort "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/primary/mq"

	mqxConfig "gitlab.edot.id/edot/core-api/sdk/sdk-mq-go/config"
	"gitlab.edot.id/edot/core-api/sdk/sdk-mq-go/constant"
	"gitlab.edot.id/edot/core-api/sdk/sdk-mq-go/mqx"
)

type adapter struct {
	ctx                     context.Context
	productApp              app.ProductInterface
	createProductWorker     int
	editProductWorker       int
	deleteProductWorker     int
	bulkCreateProductWorker int
}

type Config struct {
	Ctx                     context.Context
	ProductApp              app.ProductInterface
	CreateProductWorker     int
	EditProductWorker       int
	DeleteProductWorker     int
	BulkCreateProductWorker int
}

// NewHandler  New handler instantiates a http handler for our product service
func NewProductMQHandler(ctx context.Context, config Config) mqPort.ProductMQHandlerInterface {
	return &adapter{
		ctx:                     ctx,
		productApp:              config.ProductApp,
		createProductWorker:     config.CreateProductWorker,
		editProductWorker:       config.EditProductWorker,
		deleteProductWorker:     config.DeleteProductWorker,
		bulkCreateProductWorker: config.BulkCreateProductWorker,
	}
}

func (a *adapter) RunBulkCreateProductConsumer() error {
	err := mqx.Consume(
		a.ctx,
		mqx.NewConsumerConfig(
			mqxConfig.ExchangeTest,
			mqxConfig.QueueTest,
			mqxConfig.RoutingTest,
			a.bulkCreateProductWorker,
			a.BulkCreateProductConsumer,
			mqxConfig.Topic,
		),
		mqxConfig.Esuite,
	)
	if err != nil {
		slog.Error(constant.EmptyQueueName, slog.Any(constant.Error, err))
		return err
	}

	return nil
}

func (a *adapter) RunTriggerCreateProductConsumer() error {
	err := mqx.Consume(
		a.ctx,
		mqx.NewConsumerConfig(
			mqxConfig.TriggerExchange,
			mqxConfig.TriggerProductCreate,
			mqxConfig.RoutingTriggerCreateProduct,
			a.createProductWorker,
			a.CreateProduct,
			mqxConfig.Topic,
		),
		mqxConfig.Esuite,
	)
	if err != nil {
		slog.Error(constant.EmptyQueueName, slog.Any(constant.Error, err))
		return err
	}

	return nil
}

func (a *adapter) RunTriggerProductUpdateConsumer() error {
	err := mqx.Consume(
		a.ctx,
		mqx.NewConsumerConfig(
			mqxConfig.TriggerEvent,
			mqxConfig.TriggerProductUpdate,
			mqxConfig.RoutingTriggerProductUpdate,
			a.editProductWorker,
			a.EditProduct,
			mqxConfig.Topic,
		),
		mqxConfig.Esuite,
	)
	if err != nil {
		slog.Error(constant.EmptyQueueName, slog.Any(constant.Error, err))
		return err
	}

	return nil
}

func (a *adapter) RunTriggerProductDeleteConsumer() error {
	err := mqx.Consume(
		a.ctx,
		mqx.NewConsumerConfig(
			mqxConfig.TriggerExchange,
			mqxConfig.TriggerProductDelete,
			mqxConfig.RoutingTriggerProductDelete,
			a.deleteProductWorker,
			a.DeleteProduct,
			mqxConfig.Topic,
		),
		mqxConfig.Esuite,
	)
	if err != nil {
		slog.Error(constant.EmptyQueueName, slog.Any(constant.Error, err))
		return err
	}

	return nil
}

func (a *adapter) Run() {
	go func() {
		err := mqx.Consume(
			a.ctx,
			mqx.NewConsumerConfig(
				mqxConfig.TriggerExchange,
				mqxConfig.TriggerProductCreate,
				mqxConfig.RoutingTriggerCreateProduct,
				a.createProductWorker,
				a.CreateProduct,
				mqxConfig.Topic,
			),
			mqxConfig.Esuite,
		)
		if err != nil {
			slog.Error(constant.EmptyQueueName, slog.Any(constant.Error, err))
			return
		}
	}()

	go func() {
		err := mqx.Consume(
			a.ctx,
			mqx.NewConsumerConfig(
				mqxConfig.TriggerEvent,
				mqxConfig.TriggerProductUpdate,
				mqxConfig.RoutingTriggerProductUpdate,
				a.editProductWorker,
				a.EditProduct,
				mqxConfig.Topic,
			),
			mqxConfig.Esuite,
		)
		if err != nil {
			slog.Error(constant.EmptyQueueName, slog.Any(constant.Error, err))
			return
		}
	}()

	go func() {
		err := mqx.Consume(
			a.ctx,
			mqx.NewConsumerConfig(
				mqxConfig.TriggerExchange,
				mqxConfig.TriggerProductDelete,
				mqxConfig.RoutingTriggerProductDelete,
				a.deleteProductWorker,
				a.DeleteProduct,
				mqxConfig.Topic,
			),
			mqxConfig.Esuite,
		)
		if err != nil {
			slog.Error(constant.EmptyQueueName, slog.Any(constant.Error, err))
			return
		}
	}()

	go func() {
		err := mqx.Consume(
			a.ctx,
			mqx.NewConsumerConfig(
				mqxConfig.ExchangeTest,
				mqxConfig.QueueTest,
				mqxConfig.RoutingTest,
				a.bulkCreateProductWorker,
				a.BulkCreateProductConsumer,
				mqxConfig.Topic,
			),
			mqxConfig.Esuite,
		)
		if err != nil {
			slog.Error(constant.EmptyQueueName, slog.Any(constant.Error, err))
			return
		}
	}()
}

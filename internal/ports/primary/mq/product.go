package mq

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ProductHandler  an interface with operations to be implemented by a specific handler, ie http, gRCP
type ProductMQHandlerInterface interface {
	// Deprecated: Use RunSomething() instead
	// The purpose is to split the consumers
	Run()

	RunBulkCreateProductConsumer() error
	RunTriggerCreateProductConsumer() error
	RunTriggerProductUpdateConsumer() error
	RunTriggerProductDeleteConsumer() error

	CreateProduct(ctx context.Context, deliveries <-chan amqp.Delivery, consumerStopProcessing chan struct{})
	EditProduct(ctx context.Context, deliveries <-chan amqp.Delivery, consumerStopProcessing chan struct{})
	DeleteProduct(ctx context.Context, deliveries <-chan amqp.Delivery, consumerStopProcessing chan struct{})
	BulkCreateProductConsumer(ctx context.Context, deliveries <-chan amqp.Delivery, consumerStopProcessing chan struct{})
}

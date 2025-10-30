package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/config"
)

func main() {
	consumer, err := config.NewProductConsumer()
	defer consumer.Stop()
	if err != nil {
		panic(err)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func(c *config.ProductConsumer) {
		if err := c.ProductMQHandler.RunTriggerProductDeleteConsumer(); err != nil {
			panic(fmt.Sprintf("Failed to run consumer: %v", err))
		}
	}(consumer)

	slog.Info("consumer ready to consume message")

	<-sigChan

	slog.Info("Shutting down the Consumer...")
}

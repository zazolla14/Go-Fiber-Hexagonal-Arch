package main

import (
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
		c.ProductMQHandler.Run()
	}(consumer)

	slog.Info("consumer ready to consume message")

	<-sigChan

	slog.Info("Shutting down the Consumer...")
}

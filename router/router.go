package router

import (
	"context"

	_ "github.com/joho/godotenv/autoload"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/primary/rest"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/middleware"
)

type router struct {
	ctx            context.Context
	restNativePort int
	restFiberPort  int
	middleware     middleware.MiddlewareInterface
	productFiber   rest.ProductFiberHandlerInterface
	productNative  rest.ProductNativeHandlerInterface
}

type Config struct {
	RestNativePort int
	RestFiberPort  int
	Shutdown       chan bool
	Middleware     middleware.MiddlewareInterface
	ProductFiber   rest.ProductFiberHandlerInterface
	ProductNative  rest.ProductNativeHandlerInterface
}

func NewHTTPRouter(ctx context.Context, config Config) *router {
	return &router{
		ctx:            ctx,
		restNativePort: config.RestNativePort,
		restFiberPort:  config.RestFiberPort,
		middleware:     config.Middleware,
		productFiber:   config.ProductFiber,
		productNative:  config.ProductNative,
	}
}

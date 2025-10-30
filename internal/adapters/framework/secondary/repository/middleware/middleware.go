package middleware

import (
	"context"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	middlewarePort "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/middleware"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/rest"
)

type middleware struct {
	accountCenter rest.AccountCenterInterface
}

type Config struct {
	AccountCenter rest.AccountCenterInterface
}

func NewMiddleware(ctx context.Context, config Config) (middlewarePort.MiddlewareInterface, error) {
	return &middleware{
		accountCenter: config.AccountCenter,
	}, nil
}

type GatewayHandler func(http.ResponseWriter, *http.Request, map[string]string) error

type GatewayDecorator func(GatewayHandler) GatewayHandler

// ApplyGatewayDecorators applies a series of decorators to a GatewayHandler.
func ApplyGatewayDecorators(handler GatewayHandler, decorators ...GatewayDecorator) GatewayHandler {
	for _, decorator := range decorators {
		handler = decorator(handler)
	}
	return handler
}

// GatewayHandlerFunc converts a GatewayHandler to a runtime.HandlerFunc.
func GatewayHandlerFunc(handler GatewayHandler) runtime.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request, pathParams map[string]string) {
		handler(w, r, pathParams)
	}
}

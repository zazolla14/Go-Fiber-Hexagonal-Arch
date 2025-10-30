package middleware

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type MiddlewareInterface interface {
	MiddlewareFiber(*fiber.Ctx) error
	MiddlewareNative(http.Handler) http.Handler
}

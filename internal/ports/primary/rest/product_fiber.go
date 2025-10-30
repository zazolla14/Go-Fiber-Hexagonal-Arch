package rest

import (
	"github.com/gofiber/fiber/v2"
)

// ProductHandler  an interface with operations to be implemented by a specific handler, ie http, gRCP
type ProductFiberHandlerInterface interface {
	CreateProduct(*fiber.Ctx) error
	EditProduct(*fiber.Ctx) error
	DeleteProduct(*fiber.Ctx) error
	GetProductById(*fiber.Ctx) error
	GetProductList(*fiber.Ctx) error
	BulkCreateProduct(*fiber.Ctx) error
}

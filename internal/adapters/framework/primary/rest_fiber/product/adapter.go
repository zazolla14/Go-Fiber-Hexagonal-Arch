package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/app"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/primary/rest"
)

type adapter struct {
	productApp app.ProductInterface
}

// NewHandler  New handler instantiates a http handler for our product service
func NewProductFiberHandler(productApp app.ProductInterface) rest.ProductFiberHandlerInterface {
	return &adapter{productApp: productApp}
}

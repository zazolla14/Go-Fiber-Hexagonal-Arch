package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/app"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/primary/rest"
)

type adapter struct {
	productApp app.ProductInterface
}

// NewHandler  New handler instantiates a http handler for our product service
func NewProductNativeHandler(productApp app.ProductInterface) rest.ProductNativeHandlerInterface {
	return &adapter{productApp: productApp}
}

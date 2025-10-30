package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/app"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/primary/gateway"
)

type adapter struct {
	productApp app.ProductInterface
}

// NewHandler  New handler instantiates a http handler for our product service
func NewProductGatewayHandler(productApp app.ProductInterface) gateway.ProductGatewayHandlerInterface {
	return &adapter{productApp: productApp}
}

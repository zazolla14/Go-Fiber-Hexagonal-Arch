package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/core"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/cache"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/db"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/event"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/grpc"
)

type product struct {
	db            db.ProductDBInterface
	cache         cache.ProductCacheInterface
	event         event.EventInterface
	productClient grpc.ProductGrpcInterface
}

type Config struct {
	DB            db.ProductDBInterface
	Cache         cache.ProductCacheInterface
	Event         event.EventInterface
	ProductClient grpc.ProductGrpcInterface
}

func NewProduct(config Config) core.ProductInterface {
	return &product{
		db:            config.DB,
		cache:         config.Cache,
		event:         config.Event,
		productClient: config.ProductClient,
	}
}

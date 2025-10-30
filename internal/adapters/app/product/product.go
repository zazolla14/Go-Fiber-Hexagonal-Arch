package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/app"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/core"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/cache"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/db"
)

type product struct {
	db    db.ProductDBInterface
	cache cache.ProductCacheInterface
	core  core.ProductInterface
}

type Config struct {
	DB    db.ProductDBInterface
	Cache cache.ProductCacheInterface
	Core  core.ProductInterface
}

func NewProduct(config Config) app.ProductInterface {
	return &product{
		db:    config.DB,
		cache: config.Cache,
		core:  config.Core,
	}
}

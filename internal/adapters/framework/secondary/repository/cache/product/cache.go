package cache

import (
	"github.com/redis/go-redis/v9"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/cache"
)

type productCache struct {
	client *redis.Client
}

type Config struct {
	Client *redis.Client
}

func NewProductCache(config Config) cache.ProductCacheInterface {
	return &productCache{
		client: config.Client,
	}
}

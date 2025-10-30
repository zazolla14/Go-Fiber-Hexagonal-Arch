package db

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/db"
	"go.mongodb.org/mongo-driver/mongo"
)

type productDB struct {
	client     *mongo.Client
	collection *mongo.Collection
}

type Config struct {
	Client     *mongo.Client
	DBName     string
	Collection string
}

func NewProductDB(config Config) db.ProductDBInterface {
	collection := config.Client.Database(config.DBName).Collection(config.Collection)

	return &productDB{
		client:     config.Client,
		collection: collection,
	}
}

func (client *productDB) GetClient() *mongo.Client {
	return client.client
}

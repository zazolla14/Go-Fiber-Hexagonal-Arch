package db

import (
	"context"
	"errors"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/model"
	uerr "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/util/error"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func (client *productDB) GetProductById(ctx context.Context, id string) (response entity.Product, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:db:product:GetProductById")
	defer span.End()

	var product model.Product
	objectId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		otelx.SetOpenTelemetryError(span, err, uerr.FailedToConvertMongoDBObjectID)
		return response, err
	}
	filter := bson.M{"_id": objectId}

	err = client.collection.FindOne(ctx, filter).Decode(&product)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			otelx.SetOpenTelemetryError(span, err, uerr.ProductNotFound)
			return response, errors.New(uerr.ProductNotFound)
		}
		otelx.SetOpenTelemetryError(span, err, "failed to get product")
		return response, err
	}
	response = product.ToDomain()

	return response, nil
}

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
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (client *productDB) DeleteProduct(ctx context.Context, request entity.Product) (response entity.Product, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:db:product:DeleteProduct")
	defer span.End()

	var product model.Product

	objectId, err := primitive.ObjectIDFromHex(request.Id)
	if err != nil {
		otelx.SetOpenTelemetryError(span, err, uerr.FailedToConvertMongoDBObjectID)
		return response, err
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	err = client.collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": objectId, "status": bson.M{"$ne": entity.StatusDeleted}},
		bson.D{
			{
				Key: "$set", Value: bson.D{
					{Key: "status", Value: request.Status},
					{Key: "deleted_at", Value: request.DeletedAt},
					{Key: "deleted_by", Value: request.UpdatedBy}},
			},
		},
		opts,
	).Decode(&product)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			otelx.SetOpenTelemetryError(span, err, uerr.ProductNotFound)
			return response, errors.New(uerr.ProductNotFound)
		}
		otelx.SetOpenTelemetryError(span, err, "failed to delete product")
		return response, err
	}
	response = product.ToDomain()

	return response, nil
}

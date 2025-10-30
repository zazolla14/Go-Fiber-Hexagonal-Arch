package db

import (
	"context"
	"errors"
	"reflect"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/model"
	uerr "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/util/error"
	"gitlab.edot.id/edot/core-api/go-lib/validation"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (client *productDB) UpdateProduct(ctx context.Context, request entity.Product) (response entity.Product, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:db:product:UpdateProduct")
	defer span.End()

	var product model.Product

	objectId, err := primitive.ObjectIDFromHex(request.Id)
	if err != nil {
		otelx.SetOpenTelemetryError(span, err, uerr.FailedToConvertMongoDBObjectID)
		return response, err
	}
	updatedProduct := bson.D{}

	values := reflect.ValueOf(model.ProductEntityToRepo(request))
	types := values.Type()
	for i := 0; i < values.NumField(); i++ {
		if types.Field(i).Name != "Id" && !validation.IsEmptyStruct(values.Field(i)) {
			updatedProduct = append(updatedProduct, primitive.E{Key: types.Field(i).Tag.Get("bson"), Value: values.Field(i).Interface()})
		}
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	err = client.collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": objectId, "status": bson.M{"$ne": entity.StatusDeleted}},
		bson.D{
			{Key: "$set", Value: updatedProduct},
		},
		opts,
	).Decode(&product)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			otelx.SetOpenTelemetryError(span, err, uerr.ProductNotFound)
			return response, errors.New(uerr.ProductNotFound)
		}
		otelx.SetOpenTelemetryError(span, err, "failed to update product")
		return response, err
	}
	response = product.ToDomain()

	return response, nil
}

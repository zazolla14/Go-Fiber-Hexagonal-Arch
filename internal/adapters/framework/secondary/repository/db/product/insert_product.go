package db

import (
	"context"
	"time"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/model"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (client *productDB) InsertProduct(ctx context.Context, request entity.Product) (response entity.Product, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:db:product:InsertProduct")
	defer span.End()

	timeNow := time.Now()
	request.Status = entity.StatusActive
	request.CreatedAt = timeNow.Unix()
	request.UpdatedAt = timeNow.Unix()

	result, err := client.collection.InsertOne(ctx, model.ProductEntityToRepo(request))
	if err != nil {
		otelx.SetOpenTelemetryError(span, err, "failed to insert product")
		return response, err
	}
	response = request
	response.Id = result.InsertedID.(primitive.ObjectID).Hex()

	return response, nil
}

package db

import (
	"context"
	"time"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/model"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (client *productDB) BulkInsertProduct(ctx context.Context, request []entity.Product) (err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:db:product:BulkInsertProduct")
	defer span.End()

	bulkOption := options.BulkWriteOptions{}

	_, err = client.collection.BulkWrite(ctx, client.InsertManyProductBuilder(ctx, request), &bulkOption)
	if err != nil {
		otelx.SetOpenTelemetryError(span, err, "failed to bulk write insert product")
		return err
	}

	return nil
}

func (client *productDB) InsertManyProductBuilder(ctx context.Context, request []entity.Product) []mongo.WriteModel {
	_, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:db:product:InsertManyProductBuilder")
	defer span.End()

	timeNow := time.Now()

	var result []mongo.WriteModel
	for _, v := range request {
		v.Status = entity.StatusActive
		v.CreatedAt = timeNow.Unix()
		v.UpdatedAt = timeNow.Unix()

		operation := mongo.NewInsertOneModel()

		operation.SetDocument(model.ProductEntityToRepo(v))

		result = append(result, operation)
	}
	return result
}

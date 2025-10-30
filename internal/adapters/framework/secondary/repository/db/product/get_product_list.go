package db

import (
	"context"
	"errors"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/model"
	uerr "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/util/error"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (client *productDB) GetProductList(ctx context.Context, request entity.ProductFilter) (response []entity.Product, pagination entity.Pagination, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:db:product:GetProductList")
	defer span.End()

	var currentPage, limit int64
	if request.Limit <= 0 || request.Page <= 0 {
		currentPage, limit = 1, 10
	} else {
		currentPage, limit = request.Page, request.Limit
	}
	skip := int64((currentPage - 1) * limit)

	var pipeline bson.D

	if request.Status != "" {
		pipeline = append(pipeline, bson.E{Key: "status", Value: request.Status})
	} else {
		pipeline = append(pipeline, bson.E{Key: "status", Value: bson.M{"$ne": entity.StatusDeleted}})
	}

	if request.Keyword != "" {
		regex := `(?i).*` + request.Keyword + `.*`

		pipeline = append(pipeline,
			bson.E{
				Key: "$or",
				Value: bson.A{
					bson.E{
						Key: "name",
						Value: bson.E{
							Key:   "$regex",
							Value: regex,
						},
					},
					bson.E{
						Key: "code",
						Value: bson.E{
							Key:   "$regex",
							Value: regex,
						},
					},
				},
			})
	}

	var sort bson.M
	if request.SortField != "" && request.SortDirection != "" {
		var direction = 1 // Ascending
		switch request.SortDirection {
		case entity.SortDirectionDESC:
			direction = -1
		}
		sort = bson.M{request.SortField: direction}
	} else {
		sort = bson.M{"code": 1}
	}

	cursor, err := client.collection.Find(ctx, pipeline, &options.FindOptions{
		Skip:  &skip,
		Limit: &limit,
		Sort:  sort,
	})
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			otelx.SetOpenTelemetryError(span, err, uerr.ProductNotFound)
			return response, pagination, errors.New(uerr.ProductNotFound)
		}
		otelx.SetOpenTelemetryError(span, err, "failed to get product")
		return response, pagination, err
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var product model.Product
		err := cursor.Decode(&product)
		if err != nil {
			otelx.SetOpenTelemetryError(span, err, "failed to decode product")
			return response, pagination, err
		}
		response = append(response, product.ToDomain())
	}

	pagination.Total, err = client.collection.CountDocuments(ctx, pipeline)
	if err != nil {
		otelx.SetOpenTelemetryError(span, err, "failed to count product documents")
		return response, pagination, err
	}

	pagination.Limit = limit
	pagination.Page = currentPage
	if pagination.Total > 0 && pagination.Total/limit < 1 {
		pagination.TotalPage = 1
	} else {
		pagination.TotalPage = pagination.Total / limit
	}

	return response, pagination, nil
}

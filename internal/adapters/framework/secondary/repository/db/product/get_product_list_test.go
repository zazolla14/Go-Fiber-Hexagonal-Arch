package db

import (
	"errors"
	"testing"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func Test_GetProductList(t *testing.T) {
	initTest()
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("Test_GetProductList", func(db *mtest.T) {
		dbDummy := NewProductDB(Config{
			Client:     db.Client,
			DBName:     db.DB.Name(),
			Collection: db.Coll.Name(),
		})

		for _, tc := range getProductListTestCases() {
			if tc.Error != nil {
				if errors.Is(tc.Error, mongo.ErrNoDocuments) {
					db.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{
						Code:    1,
						Message: mongo.ErrNoDocuments.Error(),
					}))
				} else {
					db.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{
						Code:    1,
						Message: errorDummy.Error(),
					}))
				}

				response, pagination, err := dbDummy.GetProductList(ctx, tc.Request)
				Err(t, err)
				Equal(t, response, tc.Response)
				Equal(t, pagination, tc.Pagination)
			} else {
				first := mtest.CreateCursorResponse(1, db.DB.Name()+"."+db.Coll.Name(), mtest.FirstBatch, bson.D{
					{Key: "ok", Value: 1},
					{Key: "_id", Value: objectIdDummy},
					{Key: "code", Value: "P001"},
					{Key: "name", Value: "Product 01"},
					{Key: "status", Value: entity.StatusActive},
					{Key: "created_at", Value: timenowDummy.Unix()},
					{Key: "created_by", Value: 1},
					{Key: "updated_at", Value: timenowDummy.Unix()},
					{Key: "updated_by", Value: 1},
				})
				killCursors := mtest.CreateCursorResponse(0, db.DB.Name()+"."+db.Coll.Name(), mtest.NextBatch)
				count := mtest.CreateCursorResponse(2, db.DB.Name()+"."+db.Coll.Name(), mtest.FirstBatch, bson.D{
					{Key: "ok", Value: 1},
					{Key: "n", Value: 1},
				})
				db.AddMockResponses(first, killCursors, count)

				response, pagination, err := dbDummy.GetProductList(ctx, tc.Request)
				NoErr(t, err)
				Equal(t, response, tc.Response)
				Equal(t, pagination, tc.Pagination)
			}
		}
	})
}

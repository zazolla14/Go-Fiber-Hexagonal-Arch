package db

import (
	"errors"
	"testing"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func Test_DeleteProduct(t *testing.T) {
	initTest()
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("Test_DeleteProduct", func(db *mtest.T) {
		dbDummy := NewProductDB(Config{
			Client:     db.Client,
			DBName:     db.DB.Name(),
			Collection: db.Coll.Name(),
		})

		for _, tc := range deleteProductTestCases() {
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

				response, err := dbDummy.DeleteProduct(ctx, tc.Request)
				Err(t, err)
				Equal(t, response, tc.Response)
			} else {
				okResponse := bson.D{
					{Key: "ok", Value: 1},
					{Key: "value", Value: bson.D{
						{Key: "_id", Value: objectIdDummy},
						{Key: "code", Value: "P001"},
						{Key: "name", Value: "Product 01"},
						{Key: "status", Value: entity.StatusDeleted},
						{Key: "created_at", Value: timenowDummy.Unix()},
						{Key: "created_by", Value: 1},
						{Key: "updated_at", Value: timenowDummy.Unix()},
						{Key: "updated_by", Value: 1},
						{Key: "deleted_at", Value: timenowDummy.Unix()},
					}},
				}
				db.AddMockResponses(okResponse)
				response, err := dbDummy.DeleteProduct(ctx, tc.Request)
				NoErr(t, err)
				Equal(t, response, tc.Response)
			}
		}
	})
}

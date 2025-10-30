package db

import (
	"testing"

	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func Test_InsertProduct(t *testing.T) {
	initTest()
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("Test_InsertProduct", func(db *mtest.T) {
		dbDummy := NewProductDB(Config{
			Client:     db.Client,
			DBName:     db.DB.Name(),
			Collection: db.Coll.Name(),
		})

		for _, tc := range insertProductTestCases() {
			if tc.Error != nil {
				db.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{
					Code:    1,
					Message: errorDummy.Error(),
				}))

				response, err := dbDummy.InsertProduct(ctx, tc.Request)
				Err(t, err)
				Equal(t, response, tc.Response)
			} else {
				db.AddMockResponses(mtest.CreateSuccessResponse())
				response, err := dbDummy.InsertProduct(ctx, tc.Request)
				NoErr(t, err)
				Equal(t, response, tc.Response)
			}
		}
	})
}

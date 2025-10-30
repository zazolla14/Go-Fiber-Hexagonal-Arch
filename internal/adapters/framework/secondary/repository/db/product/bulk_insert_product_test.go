package db

import (
	"testing"

	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func Test_BulkInsertProduct(t *testing.T) {
	initTest()
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("Test_BulkInsertProduct", func(db *mtest.T) {
		dbDummy := NewProductDB(Config{
			Client:     db.Client,
			DBName:     db.DB.Name(),
			Collection: db.Coll.Name(),
		})

		for _, tc := range bulkInsertProductTestCases() {
			if tc.Error != nil {
				db.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{
					Code:    1,
					Message: errorDummy.Error(),
				}))

				err := dbDummy.BulkInsertProduct(ctx, tc.Request)
				Err(t, err)
			} else {
				db.AddMockResponses(mtest.CreateSuccessResponse())
				err := dbDummy.BulkInsertProduct(ctx, tc.Request)
				NoErr(t, err)
			}
		}
	})
}

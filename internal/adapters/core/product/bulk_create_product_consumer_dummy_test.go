package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"go.mongodb.org/mongo-driver/mongo"
)

type bulkCreateProductConsumerTestCasesPayload struct {
	TestingName    string
	Request        []entity.Product
	EventID        string
	DatabaseError  error
	DatabaseClient *mongo.Client
}

func bulkCreateProductConsumerTestCases() []bulkCreateProductConsumerTestCasesPayload {
	return []bulkCreateProductConsumerTestCasesPayload{
		{
			TestingName: "bulkCreateProductConsumer Postive Case",
			Request: []entity.Product{
				{
					Id:        objectIdDummy.Hex(),
					Code:      "P001",
					Name:      "Product 01",
					Status:    entity.StatusActive,
					CreatedAt: timenowDummy.Unix(),
					CreatedBy: 1,
					UpdatedAt: timenowDummy.Unix(),
					UpdatedBy: 1,
				},
			},
			EventID:        objectIdDummy.Hex(),
			DatabaseClient: dbMock.GetClient(),
		},
		{
			TestingName:   "bulkCreateProductConsumer Negative Case - Database Error",
			EventID:       objectIdDummy.Hex(),
			DatabaseError: errorDummy,
		},
	}
}

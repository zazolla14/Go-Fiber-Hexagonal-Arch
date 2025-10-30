package db

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"go.mongodb.org/mongo-driver/mongo"
)

type insertProductTestCasesPayload struct {
	TestingName string
	Request     entity.Product
	Response    entity.Product
	Error       error
}

func insertProductTestCases() []insertProductTestCasesPayload {
	return []insertProductTestCasesPayload{
		{
			TestingName: "insertProduct Postive Case",
			Request: entity.Product{
				Id:        objectIdDummy.Hex(),
				Code:      "P001",
				Name:      "Product 01",
				Status:    entity.StatusActive,
				CreatedAt: timenowDummy.Unix(),
				CreatedBy: 1,
				UpdatedAt: timenowDummy.Unix(),
				UpdatedBy: 1,
			},
			Response: entity.Product{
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
		{
			TestingName: "insertProduct Negative Case - Error",
			Error:       errorDummy,
		},
		{
			TestingName: "insertProduct Negative Case - Error - No Document",
			Error:       mongo.ErrNoDocuments,
		},
	}
}

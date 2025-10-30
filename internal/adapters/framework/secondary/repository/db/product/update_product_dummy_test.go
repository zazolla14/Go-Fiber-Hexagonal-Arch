package db

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"go.mongodb.org/mongo-driver/mongo"
)

type updateProductTestCasesPayload struct {
	TestingName string
	Request     entity.Product
	Response    entity.Product
	Error       error
}

func updateProductTestCases() []updateProductTestCasesPayload {
	return []updateProductTestCasesPayload{
		{
			TestingName: "updateProduct Postive Case",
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
			TestingName: "updateProduct Negative Case - Error",
			Error:       errorDummy,
		},
		{
			TestingName: "updateProduct Negative Case - Error - No Document",
			Error:       mongo.ErrNoDocuments,
		},
	}
}

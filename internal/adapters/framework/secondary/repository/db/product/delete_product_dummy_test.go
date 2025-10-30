package db

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"go.mongodb.org/mongo-driver/mongo"
)

type deleteProductTestCasesPayload struct {
	TestingName string
	Request     entity.Product
	Response    entity.Product
	Error       error
}

func deleteProductTestCases() []deleteProductTestCasesPayload {
	return []deleteProductTestCasesPayload{
		{
			TestingName: "deleteProduct Postive Case",
			Request: entity.Product{
				Id:        objectIdDummy.Hex(),
				Code:      "P001",
				Name:      "Product 01",
				Status:    entity.StatusDeleted,
				CreatedAt: timenowDummy.Unix(),
				CreatedBy: 1,
				UpdatedAt: timenowDummy.Unix(),
				UpdatedBy: 1,
				DeletedAt: timenowDummy.Unix(),
			},
			Response: entity.Product{
				Id:        objectIdDummy.Hex(),
				Code:      "P001",
				Name:      "Product 01",
				Status:    entity.StatusDeleted,
				CreatedAt: timenowDummy.Unix(),
				CreatedBy: 1,
				UpdatedAt: timenowDummy.Unix(),
				UpdatedBy: 1,
				DeletedAt: timenowDummy.Unix(),
			},
		},
		{
			TestingName: "deleteProduct Negative Case - Error",
			Error:       errorDummy,
		},
		{
			TestingName: "deleteProduct Negative Case - Error - No Document",
			Error:       mongo.ErrNoDocuments,
		},
	}
}

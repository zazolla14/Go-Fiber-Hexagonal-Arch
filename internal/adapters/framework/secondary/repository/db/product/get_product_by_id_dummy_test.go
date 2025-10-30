package db

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"go.mongodb.org/mongo-driver/mongo"
)

type getProductByIdTestCasesPayload struct {
	TestingName string
	Request     string
	Response    entity.Product
	Error       error
}

func getProductByIdTestCases() []getProductByIdTestCasesPayload {
	return []getProductByIdTestCasesPayload{
		{
			TestingName: "getProductById Postive Case",
			Request:     objectIdDummy.Hex(),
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
			TestingName: "getProductById Negative Case - Error",
			Error:       errorDummy,
		},
		{
			TestingName: "getProductById Negative Case - Error - No Document",
			Error:       mongo.ErrNoDocuments,
		},
	}
}

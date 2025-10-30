package db

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"go.mongodb.org/mongo-driver/mongo"
)

type getProductListTestCasesPayload struct {
	TestingName string
	Request     entity.ProductFilter
	Response    []entity.Product
	Pagination  entity.Pagination
	Error       error
}

func getProductListTestCases() []getProductListTestCasesPayload {
	return []getProductListTestCasesPayload{
		{
			TestingName: "getProductList Postive Case",
			Request: entity.ProductFilter{
				Page:  1,
				Limit: 10,
			},
			Response: []entity.Product{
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
			Pagination: entity.Pagination{
				Total:     1,
				Limit:     10,
				Page:      1,
				TotalPage: 1,
			},
		},
		{
			TestingName: "getProductList Negative Case - Error",
			Error:       errorDummy,
		},
		{
			TestingName: "getProductList Negative Case - Error - No Document",
			Error:       mongo.ErrNoDocuments,
		},
	}
}

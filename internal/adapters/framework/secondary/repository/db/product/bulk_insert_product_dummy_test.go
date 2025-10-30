package db

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type bulkInsertProductTestCasesPayload struct {
	TestingName string
	Request     []entity.Product
	Error       error
}

func bulkInsertProductTestCases() []bulkInsertProductTestCasesPayload {
	return []bulkInsertProductTestCasesPayload{
		{
			TestingName: "bulkInsertProduct Postive Case",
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
		},
		{
			TestingName: "bulkInsertProduct Negative Case - Error",
			Error:       errorDummy,
		},
	}
}

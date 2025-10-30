package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type bulkCreateProductTestCasesPayload struct {
	TestingName  string
	Request      []entity.Product
	MarshalError error
	EventError   error
}

func bulkCreateProductTestCases() []bulkCreateProductTestCasesPayload {
	return []bulkCreateProductTestCasesPayload{
		{
			TestingName: "bulkCreateProduct Postive Case",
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
			TestingName: "bulkCreateProduct Negative Case - Event Error",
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
			EventError: errorDummy,
		},
	}
}

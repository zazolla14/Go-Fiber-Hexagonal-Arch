package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type getProductByIdTestCasesPayload struct {
	TestingName  string
	Request      string
	CoreResponse entity.Product
	CoreError    error
}

func getProductByIdTestCases() []getProductByIdTestCasesPayload {
	return []getProductByIdTestCasesPayload{
		{
			TestingName: "getProductById Postive Case",
			Request:     objectIdDummy.Hex(),
			CoreResponse: entity.Product{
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
			TestingName: "getProductById Negative Case",
			CoreError:   errorDummy,
		},
	}
}

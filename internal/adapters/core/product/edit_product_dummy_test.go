package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type editProductTestCasesPayload struct {
	TestingName      string
	Request          entity.Product
	DatabaseResponse entity.Product
	DatabaseError    error
	RedisError       error
}

func editProductTestCases() []editProductTestCasesPayload {
	return []editProductTestCasesPayload{
		{
			TestingName: "editProduct Postive Case",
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
			DatabaseResponse: entity.Product{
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
			TestingName:   "editProduct Negative Case - Database Error",
			DatabaseError: errorDummy,
		},
		{
			TestingName: "createProduct Negative Case - Redis Error",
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
			DatabaseResponse: entity.Product{
				Id:        objectIdDummy.Hex(),
				Code:      "P001",
				Name:      "Product 01",
				Status:    entity.StatusActive,
				CreatedAt: timenowDummy.Unix(),
				CreatedBy: 1,
				UpdatedAt: timenowDummy.Unix(),
				UpdatedBy: 1,
			},
			RedisError: errorDummy,
		},
	}
}

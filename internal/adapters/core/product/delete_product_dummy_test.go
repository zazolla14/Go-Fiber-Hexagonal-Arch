package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type deleteProductTestCasesPayload struct {
	TestingName      string
	Request          entity.Product
	DatabaseResponse entity.Product
	DatabaseError    error
	RedisError       error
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
			},
			DatabaseResponse: entity.Product{
				Id:        objectIdDummy.Hex(),
				Code:      "P001",
				Name:      "Product 01",
				Status:    entity.StatusDeleted,
				CreatedAt: timenowDummy.Unix(),
				CreatedBy: 1,
				UpdatedAt: timenowDummy.Unix(),
				UpdatedBy: 1,
			},
		},
		{
			TestingName:   "deleteProduct Negative Case - Database Error",
			DatabaseError: errorDummy,
		},
		{
			TestingName: "deleteProduct Negative Case - Redis Error",
			Request: entity.Product{
				Id:        objectIdDummy.Hex(),
				Code:      "P001",
				Name:      "Product 01",
				Status:    entity.StatusDeleted,
				CreatedAt: timenowDummy.Unix(),
				CreatedBy: 1,
				UpdatedAt: timenowDummy.Unix(),
				UpdatedBy: 1,
			},
			RedisError: errorDummy,
		},
	}
}

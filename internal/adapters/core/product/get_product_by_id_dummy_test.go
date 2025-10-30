package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type getProductByIdTestCasesPayload struct {
	TestingName      string
	Request          string
	DatabaseResponse entity.Product
	DatabaseError    error
	RedisResponse    entity.Product
	RedisError       error
}

func getProductByIdTestCases() []getProductByIdTestCasesPayload {
	return []getProductByIdTestCasesPayload{
		{
			TestingName: "getProductById Postive Case - Redis",
			Request:     objectIdDummy.Hex(),
			RedisResponse: entity.Product{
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
			TestingName: "getProductById Postive Case - Database",
			Request:     objectIdDummy.Hex(),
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
			TestingName:   "getProductById Negative Case - Database Error",
			Request:       objectIdDummy.Hex(),
			DatabaseError: errorDummy,
		},
		// {
		// 	TestingName:   "getProductById Positive Case - Database with Redis Error",
		// 	Request:       objectIdDummy.Hex(),
		// 	RedisResponse: entity.Product{},
		// 	RedisError:    errorDummy,
		// 	DatabaseResponse: entity.Product{
		// 		Id:        objectIdDummy.Hex(),
		// 		Code:      "P001",
		// 		Name:      "Product 01",
		// 		Status:    entity.StatusActive,
		// 		CreatedAt: timenowDummy.Unix(),
		// 		CreatedBy: 1,
		// 		UpdatedAt: timenowDummy.Unix(),
		// 		UpdatedBy: 1,
		// 	},
		// },
	}
}

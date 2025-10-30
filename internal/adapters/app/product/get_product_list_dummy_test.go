package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type getProductListTestCasesPayload struct {
	TestingName                string
	Request                    entity.ProductFilter
	DatabaseProductResponse    []entity.Product
	DatabasePaginationResponse entity.Pagination
	DatabaseError              error
}

func getProductListTestCases() []getProductListTestCasesPayload {
	return []getProductListTestCasesPayload{
		{
			TestingName: "getProductList Postive Case",
			Request: entity.ProductFilter{
				Keyword:       "",
				Status:        entity.StatusActive,
				SortField:     "",
				SortDirection: "",
				Page:          1,
				Limit:         10,
			},
			DatabaseProductResponse: []entity.Product{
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
			DatabasePaginationResponse: entity.Pagination{
				Total:     1,
				Limit:     10,
				Page:      1,
				TotalPage: 1,
			},
		},
		{
			TestingName:   "getProductList Negative Case",
			DatabaseError: errorDummy,
		},
	}
}

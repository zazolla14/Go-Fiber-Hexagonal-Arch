package product

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type bulkCreateProductConsumerTestCasesPayload struct {
	TestingName string
	Request     []entity.Product
	EventID     string
	CoreError   error
}

func bulkCreateProductConsumerTestCases() []bulkCreateProductConsumerTestCasesPayload {
	return []bulkCreateProductConsumerTestCasesPayload{
		{
			TestingName: "bulkCreateProductConsumer Postive Case",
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
			EventID: objectIdDummy.Hex(),
		},
		{
			TestingName: "bulkCreateProductConsumer Negative Case",
			CoreError:   errorDummy,
		},
	}
}

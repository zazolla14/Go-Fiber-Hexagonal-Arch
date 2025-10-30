package product

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

func TestGetProductByIdFromRPC(t *testing.T) {
	initTest(t)

	type input struct {
		ID string
	}

	tests := []struct {
		name           string
		in             input
		mockDependency func(in input)
		assertFn       func(*testing.T, *entity.Product, error)
	}{
		{
			name: "Successfully get product by ID from RPC",
			in: input{
				ID: objectIdDummy.Hex(),
			},
			mockDependency: func(in input) {
				coreMock.EXPECT().GetProductByIdFromRPC(gomock.Any(), in.ID).Return(&entity.Product{
					Id:        objectIdDummy.Hex(),
					Code:      "P001",
					Name:      "Product 01",
					Status:    entity.StatusActive,
					CreatedAt: timenowDummy.Unix(),
					CreatedBy: 1,
					UpdatedAt: timenowDummy.Unix(),
					UpdatedBy: 1,
				}, nil).Times(1)
			},
			assertFn: func(t *testing.T, response *entity.Product, err error) {
				assert.Nil(t, err)
				assert.Equal(t, objectIdDummy.Hex(), response.Id)
			},
		},
		{
			name: "Failed to get product by ID from RPC",
			in: input{
				ID: objectIdDummy.Hex(),
			},
			mockDependency: func(in input) {
				coreMock.EXPECT().GetProductByIdFromRPC(gomock.Any(), in.ID).Return(nil, errorDummy).Times(1)
			},
			assertFn: func(t *testing.T, response *entity.Product, err error) {
				assert.NotNil(t, err)
				assert.Equal(t, errorDummy, err)
				assert.Nil(t, response)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.mockDependency(tc.in)
			response, err := appDummy.GetProductByIdFromRPC(ctx, tc.in.ID)
			tc.assertFn(t, response, err)
		})
	}
}

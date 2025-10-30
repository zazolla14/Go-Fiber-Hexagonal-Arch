package product_test

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/grpc/product"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto"
	pm "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto/mock"
	"golang.org/x/net/context"
	gstatus "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetProductById(t *testing.T) {
	dummyObjectId := "60c72b2f9b1e8c001c8e4d3f" // Example ObjectId in string format
	type dependency struct {
		ProductServiceClient *pm.MockProductServiceClient
	}

	type input struct {
		ID string
	}

	tests := []struct {
		name           string
		in             input
		mockDependency func(d *dependency, in input)
		assertFn       func(*testing.T, *entity.Product, error)
	}{
		{
			name: "Successfully get product by ID from RPC",
			in: input{
				ID: dummyObjectId,
			},
			mockDependency: func(d *dependency, in input) {
				d.ProductServiceClient.EXPECT().
					GetProductById(gomock.Any(), &proto.GetProductByIdRequest{Id: in.ID}).
					Return(&proto.GetProductByIdResponse{
						Product: &proto.Product{
							Id:   dummyObjectId,
							Code: "P001",
							Name: "Product 1",
						},
					}, nil).Times(1)
			},
			assertFn: func(t *testing.T, response *entity.Product, err error) {
				assert.Nil(t, err)
				assert.Equal(t, dummyObjectId, response.Id)
			},
		},
		{
			name: "Request successfully but product nil",
			in: input{
				ID: dummyObjectId,
			},
			mockDependency: func(d *dependency, in input) {
				d.ProductServiceClient.EXPECT().
					GetProductById(gomock.Any(), &proto.GetProductByIdRequest{Id: in.ID}).
					Return(nil, nil).Times(1)
			},
			assertFn: func(t *testing.T, response *entity.Product, err error) {
				assert.Nil(t, err)
				assert.Nil(t, response)
			},
		},
		{
			name: "Failed to get product by ID from RPC Not Found",
			in: input{
				ID: dummyObjectId,
			},
			mockDependency: func(d *dependency, in input) {
				d.ProductServiceClient.EXPECT().
					GetProductById(gomock.Any(), &proto.GetProductByIdRequest{Id: in.ID}).
					Return(nil, buildError(codes.NotFound, "Product with given ID not found")).Times(1)
			},
			assertFn: func(t *testing.T, response *entity.Product, err error) {
				assert.NotNil(t, err)
				assert.Nil(t, response)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var (
				ctx  = context.TODO()
				ctrl = gomock.NewController(t)
				dep  = &dependency{
					ProductServiceClient: pm.NewMockProductServiceClient(ctrl),
				}
				adapter = &product.Adapter{
					ProductServiceClient: dep.ProductServiceClient,
				}
			)

			tc.mockDependency(dep, tc.in)
			response, err := adapter.GetProductById(ctx, tc.in.ID)
			tc.assertFn(t, response, err)
		})
	}
}

func buildError(stCode codes.Code, message string) error {
	ss := status.FromProto(&gstatus.Status{
		Code:    int32(stCode),
		Message: message,
	})

	return ss.Err()
}

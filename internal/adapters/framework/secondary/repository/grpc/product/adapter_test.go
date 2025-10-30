package product_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/secondary/repository/grpc/product"
	grpcPort "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/grpc"
)

func TestNewProductGrpcClient(t *testing.T) {
	type input struct {
		url string
	}

	tests := []struct {
		name     string
		in       input
		assertFn func(*testing.T, grpcPort.ProductGrpcInterface)
	}{
		{
			name: "Successfully initialize ProductGrpcClient",
			in: input{
				url: "localhost:50051",
			},
			assertFn: func(t *testing.T, i grpcPort.ProductGrpcInterface) {
				assert.NotNil(t, i, "Expected ProductGrpcClient to be initialized")
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.assertFn(t, product.NewProductGrpcClient(tc.in.url, nil))
		})
	}
}

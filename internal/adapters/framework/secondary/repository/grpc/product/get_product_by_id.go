package product

import (
	"context"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto"
)

func (a *Adapter) GetProductById(ctx context.Context, ID string) (*entity.Product, error) {
	product, err := a.ProductServiceClient.GetProductById(ctx, &proto.GetProductByIdRequest{
		Id: ID,
	})
	if err != nil {
		return nil, err
	}

	return toEntityProduct(product.GetProduct()), nil
}

func toEntityProduct(product *proto.Product) *entity.Product {
	if product == nil {
		return nil
	}

	return &entity.Product{
		Id:        product.GetId(),
		Code:      product.GetCode(),
		Name:      product.GetName(),
		Status:    entity.Status(product.GetStatus()),
		CreatedAt: product.GetCreatedAt(),
		CreatedBy: product.GetCreatedBy(),
		UpdatedAt: product.GetUpdatedAt(),
		UpdatedBy: product.GetUpdatedBy(),
		DeletedAt: product.GetDeletedAt(),
		DeletedBy: product.GetDeletedBy(),
	}
}

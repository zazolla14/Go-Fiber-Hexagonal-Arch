package rest

import (
	"context"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

type AccountCenterInterface interface {
	TokenDecode(context.Context, string) (entity.User, error)
}

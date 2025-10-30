package event

import (
	"context"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

// Repository , interface acting like a port for the event implementation
type EventInterface interface {
	CreateEvent(context.Context, entity.Event) error
}

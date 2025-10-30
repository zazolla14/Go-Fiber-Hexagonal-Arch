package event

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/event"
)

type eventClient struct {
}

type Config struct {
}

func NewEvent(config Config) event.EventInterface {
	return &eventClient{}
}

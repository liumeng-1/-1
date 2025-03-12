package handler

import (
	"context"
	"gale/engine"
	worldService "server/services/game/internal/modules/world/service"
)

type WorldHandler struct {
	worldService worldService.Service
	ctx          context.Context
}

func NewWorldHandler(worldService worldService.Service) *WorldHandler {
	return &WorldHandler{
		worldService: worldService,
		ctx:          context.Background(),
	}
}

func (h *WorldHandler) RegisterRouter(engine *engine.GaleEngine) {
	_ = engine.Group(4000, 5000)
	{

	}
}

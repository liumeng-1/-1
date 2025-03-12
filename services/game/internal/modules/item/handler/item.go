package handler

import (
	"gale/engine"
	item "server/services/game/internal/modules/item/service"
)

type ItemHandler struct {
	itemService item.Service
}

func NewItemHandler(itemService item.Service) *ItemHandler {
	return &ItemHandler{
		itemService: itemService,
	}
}

// 注册路由
func (h *ItemHandler) RegisterRouter(engine *engine.GaleEngine) {

}

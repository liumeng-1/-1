package handler

import (
	"gale/engine"
	"server/services/game/internal/modules/social/service"
)

type TradeHandler struct {
	tradeService service.Service
}

func NewTradeHandler(tradeService service.Service) *TradeHandler {
	return &TradeHandler{
		tradeService: tradeService,
	}
	
}

// RegisterRouter 注册路由
func (h *TradeHandler) RegisterRouter(e *engine.GaleEngine) {

}

package module

import (
	"server/services/game/internal/modules/player/model"
)

var _ CurrencyModule = (*currencyModule)(nil)

// 货币服务接口
type CurrencyModule interface {
}
type currencyModule struct {
	*model.Player
	notify NotifyModule
	update UpdeteFunc
}

func NewCurrencyModule(player *model.Player, notify NotifyModule, update UpdeteFunc) CurrencyModule {
	return &currencyModule{
		Player: player,
		notify: notify,
		update: update,
	}
}

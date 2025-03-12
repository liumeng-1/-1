package module

import (
	"server/services/game/internal/modules/player/model"
)

// CultivationService 修炼服务接口
type CultivationModule interface {
}

// cultivationService 修炼服务实现
type cultivationModule struct {
	*model.Player
	notify NotifyModule
	update UpdeteFunc
}

// NewCultivationModule 创建修炼服务
func NewCultivationModule(player *model.Player, notify NotifyModule, update UpdeteFunc) CultivationModule {
	return &cultivationModule{
		Player: player,
		notify: notify,
		update: update,
	}
}

package module

import (
	"fmt"

	"server/services/game/internal/common/utils"
	"server/services/game/internal/modules/player/model"

	"go.mongodb.org/mongo-driver/bson"
)

var _ DisplayModule = (*displayModule)(nil)

// DisplayModule 称谓模块接口
type DisplayModule interface {

	// ChangeName 更改名称
	ChangeName(name string) error

	// ChangeNameColor 更改名称颜色
	ChangeNameColor(color int32) error

	// ChangeWeaponModel 更改武器模型
	ChangeWeaponModel(modelID int32) error

	// ChangeFashionModel 更改时装模型
	ChangeFashionModel(modelID int32) error

	// ChangeMountModel 更改坐骑模型
	ChangeMountModel(modelID int32) error

	// ChangeAuraModel 更改光环模型
	ChangeAuraModel(modelID int32) error

	// ChangeFootprintModel 更改足迹模型
	ChangeFootprintModel(modelID int32) error

	// ChangeDyeData 更改染色数据
	ChangeDyeData(dyeData [3]int32) error
}

// displayModule 称谓模块实现
type displayModule struct {
	*model.Player
	notify NotifyModule
	update UpdeteFunc
}

// NewTitleModule 创建称谓模块
func NewDisplayModule(player *model.Player, notify NotifyModule, update UpdeteFunc) *displayModule {
	return &displayModule{
		Player: player,
		notify: notify,
		update: update,
	}
}

// ChangeName 更改名称
func (t *displayModule) ChangeName(name string) error {
	t.Lock()
	defer t.Unlock()
	if err := utils.ValidatePlayerName(name); err != nil {
		return err
	}
	t.Display.Name = name
	t.update(bson.M{"display.name": name})
	// 通知显示变化
	t.notify.NotifyDisplayInfo()
	t.notify.Tip(fmt.Sprintf("你的名称已更改为%s", name))
	return nil
}

// ChangeNameColor 更改名称颜色
func (t *displayModule) ChangeNameColor(color int32) error {
	t.Lock()
	defer t.Unlock()
	t.Display.NameColor = color
	t.update(bson.M{"display.name_color": color})
	// 通知显示变化
	t.notify.NotifyDisplayInfo()
	return nil
}

// ChangeWeaponModel 更改武器模型
func (t *displayModule) ChangeWeaponModel(modelID int32) error {
	t.Lock()
	defer t.Unlock()
	t.Display.WeaponModel = modelID
	t.update(bson.M{"display.weapon_model": modelID})
	// 通知显示变化
	t.notify.NotifyDisplayInfo()
	return nil
}

// ChangeFashionModel 更改时装模型
func (t *displayModule) ChangeFashionModel(modelID int32) error {
	t.Lock()
	defer t.Unlock()
	t.Display.FashionModel = modelID
	t.update(bson.M{"display.fashion_model": modelID})
	// 通知显示变化
	t.notify.NotifyDisplayInfo()
	return nil
}

// ChangeMountModel 更改坐骑模型
func (t *displayModule) ChangeMountModel(modelID int32) error {
	t.Lock()
	defer t.Unlock()
	t.Display.MountModel = modelID
	t.update(bson.M{"display.mount_model": modelID})
	// 通知显示变化
	t.notify.NotifyDisplayInfo()
	return nil
}

// ChangeAuraModel 更改光环模型
func (t *displayModule) ChangeAuraModel(modelID int32) error {
	t.Lock()
	defer t.Unlock()
	t.Display.AuraModel = modelID
	t.update(bson.M{"display.aura_model": modelID})
	// 通知显示变化
	t.notify.NotifyDisplayInfo()
	return nil
}

// ChangeFootprintModel 更改足迹模型
func (t *displayModule) ChangeFootprintModel(modelID int32) error {
	t.Lock()
	defer t.Unlock()
	t.Display.FootprintModel = modelID
	t.update(bson.M{"display.footprint_model": modelID})
	// 通知显示变化
	t.notify.NotifyDisplayInfo()
	return nil
}

// ChangeDyeData 更改染色数据
func (t *displayModule) ChangeDyeData(dyeData [3]int32) error {
	t.Lock()
	defer t.Unlock()
	t.Display.ColorScheme = dyeData
	t.update(bson.M{"display.colors": dyeData})
	// 通知显示变化
	t.notify.NotifyDisplayInfo()
	return nil
}

package module

import (
	"fmt"
	"time"

	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/common/datatable/table"
	"server/services/game/internal/common/utils"
	"server/services/game/internal/modules/player/model"

	"go.mongodb.org/mongo-driver/bson"
)

var _ DisplayModule = (*displayModule)(nil)

// DisplayModule 称谓模块接口
type DisplayModule interface {
	// AddTitle 添加称谓
	AddTitle(titleID int32) error

	// DeleteTitle 删除称谓
	DeleteTitle(titleID int32) error

	// SetTitle 设置当前称谓
	SetTitle(titleID int32) error

	// HideTitle 隐藏称谓
	HideTitle() error

	// AddTitleEffect 添加称谓特效
	AddTitleEffect(effectID int32, duration time.Duration) error

	// DeleteTitleEffect 删除称谓特效
	DeleteTitleEffect(effectID int32) error

	// ChangeTitleEffect 改变称谓特效
	ChangeTitleEffect(effectID int32) error

	// CheckTitleExpired 检查称谓过期
	CheckTitleExpired() error

	// CheckEffectExpired 检查特效过期
	CheckEffectExpired() error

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
	ChangeDyeData(dyeData model.Colors) error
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

// GetTitleConfig 获取称谓配置
func (t *displayModule) getTitleConfig(titleID int32) *entity.TitleEntity {
	return table.Title.GetByID(titleID)
}

// FindTitle 查找称谓
func (t *displayModule) findTitle(titleID int32) (int, *model.TitleInfo) {
	for i, title := range t.Display.Titles {
		if title.ID == titleID {
			return i, &title
		}
	}
	return -1, nil
}

// 获取称谓名称
func (t *displayModule) getTitleName(titleID int32) string {
	titleCfg := t.getTitleConfig(titleID)
	if titleCfg == nil {
		return ""
	}
	return titleCfg.Name
}

// findEffect 查找特效
func (t *displayModule) findEffect(effectID int32) (int, *model.TitleEffect) {
	for i, effect := range t.Display.Effects {
		if effect.ID == effectID {
			return i, &effect
		}
	}
	return -1, nil
}

// AddTitle 添加称谓
func (t *displayModule) AddTitle(titleID int32) error {
	t.Lock()
	defer t.Unlock()
	// 检查称谓配置
	titleCfg := t.getTitleConfig(titleID)
	if titleCfg == nil {
		return fmt.Errorf("称谓不存在数据表中")
	}
	// 检查是否已拥有
	if _, title := t.findTitle(titleID); title != nil {
		return fmt.Errorf("称谓已存在")
	}
	newTitle := model.TitleInfo{
		ID:         titleID,
		CreateTime: time.Now(),
	}
	t.Display.Titles = append(t.Display.Titles, newTitle)
	t.update(bson.M{"$push": bson.M{"display.titles": newTitle}})
	//通知称谓列表变化
	t.notify.NotifyTitleListChange()
	t.notify.Tip(fmt.Sprintf("恭喜你获得了%s称号", t.getTitleName(titleID)))
	return nil
}

// DeleteTitle 删除称谓
func (t *displayModule) DeleteTitle(titleID int32) error {
	t.Lock()
	defer t.Unlock()
	index, _ := t.findTitle(titleID)
	if index == -1 {
		return fmt.Errorf("称谓不存在")
	}
	titleCfg := t.getTitleConfig(titleID)
	if titleCfg == nil {
		return fmt.Errorf("称谓不存在数据表中")
	}
	// 检查是否可删除
	if !titleCfg.Deletable {
		return fmt.Errorf("称谓不可删除")
	}
	t.Display.Titles = append(t.Display.Titles[:index], t.Display.Titles[index+1:]...)
	// 如果是当前称谓,清除当前称谓并重新计算属性
	if t.Display.Title == titleID {
		t.Display.Title = 0
		// 重新计算属性
		t.Calculate()
		// 通知属性变化
		t.notify.NotifyAttrChange()
		t.notify.NotifyDisplayInfo()
	}
	t.update(bson.M{"display": t.Display})
	// 通知显示变化
	t.notify.NotifyTitleListChange()
	t.notify.Tip(fmt.Sprintf("你失去了%s称号", t.getTitleName(titleID)))
	return nil
}

// SetTitle 设置当前称谓
func (t *displayModule) SetTitle(titleID int32) error {
	t.Lock()
	defer t.Unlock()
	index, _ := t.findTitle(titleID)
	if index == -1 {
		return fmt.Errorf("称谓不存在")
	}
	t.Display.Titles[index].ID = titleID
	// 通知属性变化
	t.Calculate()
	t.update(bson.M{"display.title": titleID})
	// 通知显示变化
	t.notify.NotifyDisplayInfo()
	// 通知地图服务改变称谓
	t.notify.NotifyAttrChange()
	t.notify.Tip(fmt.Sprintf("你佩戴了%s称号", t.getTitleName(titleID)))
	return nil
}

// HideTitle 隐藏称谓
func (t *displayModule) HideTitle() error {
	t.Lock()
	defer t.Unlock()
	// 如果当前没有佩戴称谓,直接返回
	if t.Display.Title == 0 {
		return fmt.Errorf("你当前没有佩戴称谓")
	}
	// 隐藏当前称谓
	t.Display.Title = 0
	t.update(bson.M{"display.title": 0})
	// 通知显示变化
	t.notify.NotifyDisplayInfo()
	// 通知属性变化
	t.Calculate()
	t.notify.NotifyAttrChange()
	t.notify.Tip("隐藏称谓成功")
	return nil
}

// AddTitleEffect 添加称谓特效
func (t *displayModule) AddTitleEffect(effectID int32, duration time.Duration) error {
	t.Lock()
	defer t.Unlock()
	index, _ := t.findEffect(effectID)
	if index == -1 {
		return fmt.Errorf("特效不存在")
	}
	t.Display.Effects[index] = model.TitleEffect{
		ID:         effectID,
		CreateTime: time.Now(),
		ExpireTime: time.Now().Add(duration),
	}
	t.update(bson.M{"$push": bson.M{"display.effects": t.Display.Effects[index]}})
	// 通知特效变化
	t.notify.NotifyTitleEffectChange()
	t.notify.Tip(fmt.Sprintf("你获得了%s特效", effectID))
	return nil
}

// DeleteTitleEffect 删除称谓特效
func (t *displayModule) DeleteTitleEffect(effectID int32) error {
	t.Lock()
	defer t.Unlock()
	index, _ := t.findEffect(effectID)
	if index == -1 {
		return fmt.Errorf("特效不存在")
	}
	// 如果是当前特效,清除当前特效
	if t.Display.TitleEffect == effectID {
		t.Display.TitleEffect = 0
	}
	t.Display.Effects = append(t.Display.Effects[:index], t.Display.Effects[index+1:]...)
	t.update(bson.M{"display": t.Display})
	// 通知特效变化
	t.notify.NotifyTitleEffectChange()
	t.notify.Tip(fmt.Sprintf("你失去了%s特效", effectID))
	return nil
}

// ChangeTitleEffect 改变称谓特效
func (t *displayModule) ChangeTitleEffect(effectID int32) error {
	t.Lock()
	defer t.Unlock()
	titleCfg := t.getTitleConfig(effectID)
	if titleCfg == nil {
		return fmt.Errorf("称谓特效配置不存在")
	}
	if titleCfg.ValidTime > 0 {
		if time.Now().After(t.Display.Titles[0].CreateTime.Add(time.Duration(titleCfg.ValidTime) * time.Second)) {
			return fmt.Errorf("称谓特效已过期")
		}
		t.Display.TitleEffect = effectID
	}
	t.update(bson.M{"display.title_effect": effectID})

	t.notify.NotifyDisplayInfo()
	t.notify.Tip(fmt.Sprintf("你已成功更换称谓特效为%s", effectID))
	return nil
}

// CheckTitleExpired 检查称谓过期
func (t *displayModule) CheckTitleExpired() error {
	for _, title := range t.Display.Titles {
		titleCfg := t.getTitleConfig(title.ID)
		if titleCfg == nil {
			return fmt.Errorf("称谓不存在数据表中")
		}
		if titleCfg.ValidTime > 0 && time.Now().After(title.CreateTime.Add(time.Duration(titleCfg.ValidTime)*time.Second)) {
			t.DeleteTitle(title.ID)
		}
	}
	return nil
}

// CheckEffectExpired 检查特效过期
func (t *displayModule) CheckEffectExpired() error {
	for _, effect := range t.Display.Effects {
		if effect.ExpireTime.Before(time.Now()) {
			t.DeleteTitleEffect(effect.ID)
		}
	}
	return nil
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
func (t *displayModule) ChangeDyeData(dyeData model.Colors) error {
	t.Lock()
	defer t.Unlock()
	t.Display.Colors = dyeData
	t.update(bson.M{"display.colors": dyeData})
	// 通知显示变化
	t.notify.NotifyDisplayInfo()
	return nil
}

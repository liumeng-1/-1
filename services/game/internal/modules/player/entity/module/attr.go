package module

import (
	"fmt"

	
	"server/services/game/internal/modules/player/model"

	"go.mongodb.org/mongo-driver/bson"
)

// AttrService 属性服务接口
type AttrModule interface {
	// 气血相关
	AddHP(value uint32) error    // 增加气血
	ReduceHP(value uint32) error // 减少气血

	// 魔法相关
	AddMP(value uint32) error    // 增加魔法
	ReduceMP(value uint32) error // 减少魔法

	// 愤怒相关
	AddSP(value uint32) error    // 增加愤怒
	ReduceSP(value uint32) error // 减少愤怒

	// 体力相关
	AddEnergy(value uint32) error    // 增加体力
	ReduceEnergy(value uint32) error // 减少体力

	// 活力相关
	AddStamina(value uint32) error    // 增加活力
	ReduceStamina(value uint32) error // 减少活力

	// 潜能相关
	ResetAttributes() error // 重置属性点
}

// 属性服务实现
type attrModule struct {
	*model.Player
	notify NotifyModule
	update UpdeteFunc
}

// NewAttrModule 创建属性服务
func NewAttrModule(player *model.Player, notify NotifyModule, update UpdeteFunc) AttrModule {
	return &attrModule{
		Player: player,
		notify: notify,
		update: update,
	}
}

// modifyResourceValue 通用资源修改方法
func (m *attrModule) modifyResourceValue(resourceType string, value uint32, isAdd bool) error {
	m.Lock()
	defer m.Unlock()
	if value <= 0 {
		return nil // 无需操作
	}
	var current *uint32
	var max *uint32
	// 确定资源类型对应的字段
	switch resourceType {
	case "hp":
		current = &m.BaseInfo.HP
		max = &m.BaseInfo.HPCap
	case "mp":
		current = &m.BaseInfo.MP
		max = &m.BaseInfo.MaxMP
	case "sp":
		current = &m.BaseInfo.SP
		max = &m.BaseInfo.MaxSP
	case "energy":
		current = &m.BaseInfo.Energy
		max = &m.BaseInfo.MaxEnergy
	case "stamina":
		current = &m.BaseInfo.Stamina
		max = &m.BaseInfo.MaxStamina
	default:
		return fmt.Errorf("未知的资源类型: %s", resourceType)
	}

	// 修改前的值
	oldValue := *current

	// 根据操作类型计算新值
	actualValue := value // 实际修改的值
	if isAdd {
		// 增加值，但不超过上限
		if oldValue+value > *max {
			actualValue = *max - oldValue
		}
		*current += actualValue
	} else {
		// 减少值，但不低于0
		if oldValue < value {
			actualValue = oldValue
		}
		*current -= actualValue
	}

	// 如果没有实际变化，直接返回
	if actualValue == 0 {
		return nil
	}

	// 更新数据库，使用$inc操作符
	updateOp := bson.M{}
	if isAdd {
		updateOp["$inc"] = bson.M{
			resourceType: actualValue,
		}
	} else {
		updateOp["$inc"] = bson.M{
			resourceType: -actualValue,
		}
	}

	m.update(updateOp)

	// 通知属性变化
	m.Calculate() // 重新计算玩家属性
	m.notify.NotifyAttrChange()

	return nil
}

// AddHP 增加气血
func (m *attrModule) AddHP(value uint32) error {
	return m.modifyResourceValue("hp", value, true)
}

// ReduceHP 减少气血
func (m *attrModule) ReduceHP(value uint32) error {
	return m.modifyResourceValue("hp", value, false)
}

// AddMP 增加魔法
func (m *attrModule) AddMP(value uint32) error {
	return m.modifyResourceValue("mp", value, true)
}

// ReduceMP 减少魔法
func (m *attrModule) ReduceMP(value uint32) error {
	return m.modifyResourceValue("mp", value, false)
}

// AddSP 增加愤怒
func (m *attrModule) AddSP(value uint32) error {
	return m.modifyResourceValue("sp", value, true)
}

// ReduceSP 减少愤怒
func (m *attrModule) ReduceSP(value uint32) error {
	return m.modifyResourceValue("sp", value, false)
}

// AddEnergy 增加体力
func (m *attrModule) AddEnergy(value uint32) error {
	return m.modifyResourceValue("energy", value, true)
}

// ReduceEnergy 减少体力
func (m *attrModule) ReduceEnergy(value uint32) error {
	return m.modifyResourceValue("energy", value, false)
}

// AddStamina 增加活力
func (m *attrModule) AddStamina(value uint32) error {
	return m.modifyResourceValue("stamina", value, true)
}

// ReduceStamina 减少活力
func (m *attrModule) ReduceStamina(value uint32) error {
	return m.modifyResourceValue("stamina", value, false)
}

// ResetAttributes 重置玩家属性点
// 将基础属性重置为10+等级，重新计算潜能点
func (m *attrModule) ResetAttributes() error {
	m.Lock()
	defer m.Unlock()
	// 1. 重置基础属性为默认值 (10 + 玩家等级)
	baseValue := 10 + m.BaseInfo.Level
	m.BaseInfo.Strength = baseValue
	m.BaseInfo.Agility = baseValue
	m.BaseInfo.Constitution = baseValue
	m.BaseInfo.MagicPower = baseValue
	m.BaseInfo.Endurance = baseValue

	// 2. 计算潜能 = 等级*5 + 潜能果 + 月饼*2 + 5
	m.BaseInfo.Potential = m.BaseInfo.Level*5 + m.PotentialFruit + m.MoonCake*2 + 5
	m.update(bson.M{
		"strength":     m.BaseInfo.Strength,
		"agility":      m.BaseInfo.Agility,
		"constitution": m.BaseInfo.Constitution,
		"magic_power":  m.BaseInfo.MagicPower,
		"endurance":    m.BaseInfo.Endurance,
		"potential":    m.BaseInfo.Potential,
	})
	m.Calculate()
	// 5. 重新计算战斗属性

	// 6. 通知客户端属性变化
	m.notify.NotifyAttrChange()
	m.notify.Tip(fmt.Sprintf("属性点已重置，返还潜能点：%d", m.BaseInfo.Potential))
	return nil
}

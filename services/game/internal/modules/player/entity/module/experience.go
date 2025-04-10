package module

import (
	"fmt"
	"server/services/game/internal/modules/player/config"

	"server/services/game/internal/modules/player/model"


	"go.mongodb.org/mongo-driver/bson"
)

var _ ExperienceModule = (*experienceModule)(nil)

// ExperienceService 经验服务接口
type ExperienceModule interface {
	// 添加经验
	AddExp(exp uint64) error
	// 减少经验
	ReduceExp(exp uint64) error
	// 升级操作
	LevelUp() error
	// 是否学会阵法
	IsLearnFormation(formation uint8) bool
	// 学习阵法
	LearnFormation(formation uint8) error
}

// experienceService 经验服务实现
type experienceModule struct {
	*model.Player
	notify NotifyModule
	config *config.Config
	update UpdeteFunc
}

// NewExperienceModule 创建经验服务
func NewExperienceModule(player *model.Player, notify NotifyModule, update UpdeteFunc, config *config.Config) ExperienceModule {
	return &experienceModule{
		Player: player,
		notify: notify,
		config: config,
		update: update,
	}
}

// AddExp 增加经验
func (m *experienceModule) AddExp(value uint64) error {
	m.Lock()
	defer m.Unlock()
	// 确保值非负
	if value <= 0 {
		return nil
	}
	// 更新经验值
	m.BaseInfo.CurrentExp += value
	m.BaseInfo.GainedExp += value // 总获得经验
	m.update(bson.M{
		"$inc": bson.M{
			"current_exp": value,
			"gain_exp":    value,
		},
	})
	// 通知属性变化
	m.Calculate()
	m.notify.NotifyAttrChange()
	m.notify.NotifyBaseInfoChange()
	m.notify.Tip(fmt.Sprintf("你获得了%d点经验", value))
	return nil
}

// ReduceExp 减少经验（GM指令）
func (m *experienceModule) ReduceExp(value uint64) error {
	m.Lock()
	defer m.Unlock()
	// 确保值非负
	if value <= 0 {
		return nil
	}
	// 限制减少值不超过当前经验
	actualReduce := value
	if actualReduce > m.BaseInfo.CurrentExp {
		actualReduce = m.BaseInfo.CurrentExp
	}
	// 如果无实际变化，直接返回
	if actualReduce == 0 {
		return nil
	}
	// 更新经验值
	m.BaseInfo.CurrentExp -= actualReduce
	m.update(bson.M{
		"$inc": bson.M{
			"current_exp": -actualReduce,
		},
	})
	// 通知属性变化
	m.Calculate()
	m.notify.NotifyAttrChange()
	m.notify.Tip(fmt.Sprintf("你失去了%d点经验", actualReduce))
	m.notify.NotifyBaseInfoChange()
	return nil
}

// LevelUp 升级操作
func (m *experienceModule) LevelUp() error {
	m.Lock()
	defer m.Unlock()
	// 1. 检查是否满足升级条件

	// 1.1 检查玩家门派和等级
	if m.BaseInfo.School == model.SchoolNone && m.BaseInfo.Level >= 10 {
		return fmt.Errorf("你需要先加入门派才能继续升级")
	}

	// 1.2 检查服务器等级限制（从配置中获取）


	if m.BaseInfo.Level >= m.config.MaxLevel {
		return fmt.Errorf("等级已达上限")
	}

	// 1.3 检查特殊等级节点限制（飞升和渡劫状态）
	// 使用状态字段检查
	if m.BaseInfo.Level >= 145 && m.BaseInfo.Level < 155 && m.Boundary < model.BoundaryAscending { // 飞升状态
		return fmt.Errorf("你需要先完成飞升任务才能继续升级")
	}

	if m.BaseInfo.Level >= 155 && m.BaseInfo.Level < 175 && m.Boundary < model.BoundaryTrials { // 渡劫状态
		return fmt.Errorf("你需要先完成渡劫任务才能继续升级")
	}

	// 1.4 检查经验是否足够
	if m.BaseInfo.CurrentExp < m.BaseInfo.LevelUpExp {
		return fmt.Errorf("经验不足")
	}

	// 1.5 检查师门技能等级（等级≥20时需要满足条件）
	if m.BaseInfo.Level >= 20 {
		requiredLevel := m.BaseInfo.Level - 10
		requiredCount := uint32(4)
		// 使用PlayerSkills中的CheckLevelUpRequirement方法检查技能等级
		pass, qualifiedCount := m.checkLevelUpRequirement(requiredLevel, requiredCount)
		if !pass {
			return fmt.Errorf("你必须满足%d项师门技能达到%d级的条件才可以升级（当前满足%d项）",
				requiredCount, requiredLevel, qualifiedCount)
		}
	}

	// 2. 执行升级操作
	// 2.1 记录旧的等级
	oldLevel := m.BaseInfo.Level

	// 2.2 更新基本属性
	m.BaseInfo.Level++
	m.BaseInfo.CurrentExp -= m.BaseInfo.LevelUpExp

	// 2.3 获取下一级所需经验（从配置中获取）
	if m.config != nil && int(m.BaseInfo.Level-1) < len(m.config.LevelExpTable) {
		m.BaseInfo.LevelUpExp = m.config.LevelExpTable[m.BaseInfo.Level-1]
	} else {
		// 如果没有配置或超出范围，使用默认计算
		m.BaseInfo.LevelUpExp = m.BaseInfo.LevelUpExp * 110 / 100 // 简单地增加10%
	}

	// 2.4 增加潜能、体力上限和活力上限
	m.BaseInfo.Potential += 5
	// 2.5 增加基础属性
	m.BaseInfo.Strength++
	m.BaseInfo.Agility++
	m.BaseInfo.Constitution++
	m.BaseInfo.MagicPower++
	m.BaseInfo.Endurance++
	// 2.6 特殊等级段的额外处理（简化处理）
	if m.BaseInfo.Level == 69 {
		// 触发任务"玄奘的身世"
		m.notify.Tip("你已到达重要等级，可接取任务「玄奘的身世」")
	} else if m.BaseInfo.Level == 75 {
		// 触发任务"含冤小白龙"
		m.notify.Tip("你已到达重要等级，可接取任务「含冤小白龙」")
	} else if m.BaseInfo.Level == 111 {
		// 触发任务"三打白骨精"
		m.notify.Tip("你已到达重要等级，可接取任务「三打白骨精」")
	}
	// 3. 重新计算属性
	m.Calculate() // 这会直接修改player对象
	m.BaseInfo.HP = m.BaseInfo.MaxHP
	m.BaseInfo.HPCap = m.BaseInfo.MaxHP
	m.BaseInfo.MP = m.BaseInfo.MaxMP
	m.update(bson.M{
		"$inc": bson.M{
			"level":        1,
			"potential":    5,
			"strength":     1,
			"agility":      1,
			"constitution": 1,
			"magic_power":  1,
			"endurance":    1,
		},
	})

	// 4. 发送升级通知
	m.notify.Tip(fmt.Sprintf("恭喜你从%d级升级到了%d级!", oldLevel, m.BaseInfo.Level))
	m.notify.NotifyAttrChange()
	m.notify.NotifyBaseInfoChange()
	m.notify.NotifyMapPlayEffect(model.EffectTypeLevelUp)

	return nil
}
func (m *experienceModule) checkLevelUpRequirement(level, requiredCount uint32) (bool, uint32) {
	// 符合条件的技能数量
	qualifiedCount := uint32(0)

	// 遍历所有师门技能
	for i := range m.Skill.SchoolSkills {
		// 使用指针避免复制
		skill := &m.Skill.SchoolSkills[i]

		if skill.Level >= level {
			qualifiedCount++
		}
	}
	// 判断是否有足够的技能达到要求
	return qualifiedCount >= requiredCount, qualifiedCount
}

// IsLearnFormation 是否学会阵法
func (m *experienceModule) IsLearnFormation(formation uint8) bool {
	if formation >= 11 {
		return false
	}
	return m.Formations[formation]
}

// LearnFormation 学习阵法
func (m *experienceModule) LearnFormation(formation uint8) error {
	if formation >= 11 {
		return fmt.Errorf("阵法编号超出范围")
	}
	if m.Formations[formation] {
		return fmt.Errorf("你已经学会该阵法")
	}
	m.Formations[formation] = true
	m.update(bson.M{
		"$set": bson.M{
			"formations": m.Formations,
		},
	})
	return nil
}

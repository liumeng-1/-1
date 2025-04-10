package model

import (
	"math"
	"server/services/game/internal/common/datatable/table"

	"sync"
)

// 基础属性类型
type AttrType uint8

const (
	AttrConstitution             AttrType = iota + 1 // 体质
	AttrMagicPower                                   // 魔力
	AttrStrength                                     // 力量
	AttrEndurance                                    // 耐力
	AttrAgility                                      // 敏捷
	AttrDamage                                       // 伤害
	AttrAccuracy                                     // 命中
	AttrSpirit                                       // 灵力
	AttrSpeed                                        // 速度
	AttrDodge                                        // 躲闪
	AttrMana                                         // 魔法
	AttrHP                                           // 气血
	AttrDefense                                      // 防御
	AttrMagicDamage                                  // 法术伤害
	AttrMagicDefense                                 // 法术防御
	AttrStamina                                      // 体力
	AttrVitality                                     // 活力
	SpecialAttrHeal                                  // 治疗能力
	SpecialAttrHPRecover                             // 气血回复效果
	SpecialAttrFixedDamage                           // 固定伤害
	SpecialAttrMagicDamageResult                     // 法术伤害结果
	SpecialAttrBlock                                 // 格挡值
	SpecialAttrCritical                              // 狂暴等级
	SpecialAttrPenetrate                             // 穿刺等级
	SpecialAttrAntiPhyCritical                       // 抗物理暴击等级
	SpecialAttrMagicCritical                         // 法术暴击等级
	SpecialAttrSealHit                               // 封印命中等级
	SpecialAttrPhyCritical                           // 物理暴击等级
	SpecialAttrAntiMagCritical                       // 抗法术暴击等级
	SpecialAttrAntiSeal                              // 抵抗封印等级
	SpecialAttrDodge                                 //躲闪
	AttrHPPercent                                    // 气血百分比
	AttrMPPercent                                    // 魔法百分比
)

// AttrCalculator 属性计算器
type Attr struct {
	BaseAttrs    map[AttrType]uint32  // 基础属性保持int32
	BattleAttrs  map[AttrType]uint32  // 战斗属性
	PercentBonus map[AttrType]float32 // 百分比必须是float32
}

var (
	calculatorPool = sync.Pool{
		New: func() interface{} {
			return &Attr{
				BaseAttrs:    make(map[AttrType]uint32, 5),  // 基础属性保持int32
				BattleAttrs:  make(map[AttrType]uint32, 28), // 战斗属性
				PercentBonus: make(map[AttrType]float32, 2), // 百分比必须是float32
			}
		},
	}
)

func NewAttr() *Attr {
	return calculatorPool.Get().(*Attr)
}

// Calculate 计算玩家属性
func (p *Player) Calculate() {

	// 重置计算器状态
	p.Attr.reset()

	// 1.1 初始基础属性
	p.Attr.BaseAttrs[AttrStrength] = p.BaseInfo.Strength         // 力量
	p.Attr.BaseAttrs[AttrMagicPower] = p.BaseInfo.MagicPower     // 魔力
	p.Attr.BaseAttrs[AttrConstitution] = p.BaseInfo.Constitution // 体质
	p.Attr.BaseAttrs[AttrEndurance] = p.BaseInfo.Endurance       // 耐力
	p.Attr.BaseAttrs[AttrAgility] = p.BaseInfo.Agility           // 敏捷

	//师门技能
	for _, skill := range p.Skill.SchoolSkills {
		p.Attr.updateSchoolSkillAttr(skill.ID, skill.Level)
	}
	// 生活技能
	for _, skill := range p.Skill.LifeSkills {
		p.Attr.updateLifeSkillAttr(skill.ID, skill.Level)
	}
	// 1.2 叠加称谓属性(只计算当前佩戴的称谓)
	if p.Display.Title > 0 {
		if titleCfg := table.Title.GetByID(p.Display.Title); titleCfg != nil {
			if titleCfg.AttrType > 0 && titleCfg.AttrValue > 0 {
				attrType := AttrType(titleCfg.AttrType)
				if attrType >= AttrHPPercent {
					p.Attr.PercentBonus[attrType] = float32(titleCfg.AttrValue) / 100
				} else if attrType <= AttrAgility {
					p.Attr.BaseAttrs[attrType] += titleCfg.AttrValue
				} else {
					p.Attr.BattleAttrs[attrType] += titleCfg.AttrValue
				}
			}
		}
	}

	// 2. 根据累加后的基础属性计算战斗属性
	p.Attr.calculateBattleAttrs(p.BaseInfo.Race)

	// 3. 应用百分比加成
	p.Attr.applyPercentBonus()

	// 4. 同步属性到玩家对象
	p.Attr.syncAttrsToPlayer(p)

}

// updateSchoolSkillAttr 更新师门技能属性
func (ac *Attr) updateSchoolSkillAttr(skillID int32, level uint32) {
	skillCfg := table.SkillMaster.GetByID(skillID)
	if skillCfg == nil {
		return
	}
	// 计算属性加成 等级*倍率
	attrType := AttrType(skillCfg.AttrType)
	if attrType > 0 {
		// 累加属性加成而不是覆盖
		ac.BaseAttrs[attrType] += uint32(float32(level) * skillCfg.Multiplier)
	}
}

// updateLifeSkillAttr 更新生活技能属性
func (ac *Attr) updateLifeSkillAttr(skillID int32, level uint32) {
	skillCfg := table.Skill.GetByID(skillID)
	if skillCfg == nil {
		return
	}
	switch skillCfg.Name {
	case "强身术": // 每级加1%气血上限
		ac.PercentBonus[AttrHPPercent] = float32(level)

	case "冥想": // 每级加1%魔法上限
		ac.PercentBonus[AttrMPPercent] = float32(level)

	case "强壮": // 固定加成4点气血上限
		ac.BaseAttrs[AttrHP] += 4

	case "健身术": // 增加体力上限
		ac.BaseAttrs[AttrStamina] += 4 * level

	case "养生之道": // 增加活力上限
		ac.BaseAttrs[AttrVitality] += 4 * level
	}
}

// reset 重置计算器状态
func (ac *Attr) reset() {
	// 清空map但保留容量
	for k := range ac.BaseAttrs {
		delete(ac.BaseAttrs, k)
	}
	for k := range ac.BattleAttrs {
		delete(ac.BattleAttrs, k)
	}
	for k := range ac.PercentBonus {
		delete(ac.PercentBonus, k)
	}
}

// calculateBattleAttrs 根据累加后的基础属性计算战斗属性
func (ac *Attr) calculateBattleAttrs(race RaceType) {
	// 先计算基础5维属性
	str := float32(ac.BaseAttrs[AttrStrength])     // 力量
	mag := float32(ac.BaseAttrs[AttrMagicPower])   // 魔力
	con := float32(ac.BaseAttrs[AttrConstitution]) // 体质
	end := float32(ac.BaseAttrs[AttrEndurance])    // 耐力
	agi := float32(ac.BaseAttrs[AttrAgility])      // 敏捷

	// 根据种族计算战斗属性
	switch race {
	case RaceHuman: // 人族
		// 伤害 = 力量*0.7 + 34
		ac.BattleAttrs[AttrDamage] += uint32(math.Round(float64(str*0.7))) + 34
		// 命中 = 力量*2 + 30
		ac.BattleAttrs[AttrAccuracy] += uint32(math.Round(float64(str*2))) + 30
		// 灵力 = 力量*0.2 + 魔力*0.9 + 体质*0.3 + 耐力*0.2
		ac.BattleAttrs[AttrSpirit] += uint32(math.Round(float64(str*0.2 + mag*0.9 + con*0.3 + end*0.2)))
		// 速度 = 敏捷*0.7 + 力量*0.1 + 体质*0.1 + 耐力*0.1
		ac.BattleAttrs[AttrSpeed] += uint32(math.Round(float64(agi*0.7 + str*0.1 + con*0.1 + end*0.1)))
		// 躲闪 = 敏捷

		ac.BattleAttrs[AttrDodge] += uint32(math.Round(float64(agi)))
		// 魔法上限 = 魔力*3 + 80
		ac.BattleAttrs[AttrMana] += uint32(math.Round(float64(mag*3))) + 80
		// 气血上限 = 体质*5 + 100
		ac.BattleAttrs[AttrHP] += uint32(math.Round(float64(con*5))) + 100
		// 防御 = 耐力*1.5
		ac.BattleAttrs[AttrDefense] += uint32(math.Round(float64(end * 1.5)))

	case RaceDemon: // 魔族
		ac.BattleAttrs[AttrDamage] += uint32(math.Round(float64(str*0.8))) + 34
		ac.BattleAttrs[AttrAccuracy] += uint32(math.Round(float64(str*2.3))) + 27
		ac.BattleAttrs[AttrDefense] += uint32(math.Round(float64(end * 1.3)))
		ac.BattleAttrs[AttrSpirit] += uint32(math.Round(float64(str*0.2 + mag*0.9 + con*0.3 + end*0.2)))
		ac.BattleAttrs[AttrSpeed] += uint32(math.Round(float64(agi*0.7 + str*0.1 + con*0.1 + end*0.1)))
		ac.BattleAttrs[AttrDodge] += uint32(math.Round(float64(agi)))
		ac.BattleAttrs[AttrMana] += uint32(math.Round(float64(mag*2.5))) + 80
		ac.BattleAttrs[AttrHP] += uint32(math.Round(float64(con*6))) + 100

	case RaceGod: // 仙族
		ac.BattleAttrs[AttrDamage] += uint32(math.Round(float64(str*0.6))) + 40
		ac.BattleAttrs[AttrAccuracy] += uint32(math.Round(float64(str*1.7))) + 30
		ac.BattleAttrs[AttrDefense] += uint32(math.Round(float64(end * 1.6)))
		ac.BattleAttrs[AttrSpirit] += uint32(math.Round(float64(str*0.2 + mag*0.9 + con*0.3 + end*0.2)))
		ac.BattleAttrs[AttrSpeed] += uint32(math.Round(float64(agi*0.7 + str*0.1 + con*0.1 + end*0.1)))
		ac.BattleAttrs[AttrDodge] += uint32(math.Round(float64(agi)))
		ac.BattleAttrs[AttrMana] += uint32(math.Round(float64(mag*3.5))) + 80
		ac.BattleAttrs[AttrHP] += uint32(math.Round(float64(con*4.5))) + 100
	}
}

// applyPercentBonus 应用百分比加成
func (ac *Attr) applyPercentBonus() {
	// 遍历所有百分比加成
	for attrType, percent := range ac.PercentBonus {
		if baseValue, ok := ac.BattleAttrs[attrType]; ok {
			bonus := uint32(float32(baseValue) * percent)
			ac.BattleAttrs[attrType] = baseValue + bonus
		}
	}
}

// syncAttrsToPlayer 同步属性到玩家对象
func (ac *Attr) syncAttrsToPlayer(p *Player) {
	p.BaseInfo.MaxStamina = p.BaseInfo.Level*5 + 10 + ac.BaseAttrs[AttrStamina]
	p.BaseInfo.MaxEnergy = p.BaseInfo.Level*5 + 10 + ac.BaseAttrs[AttrVitality]
	if p.BaseInfo.Stamina > p.BaseInfo.MaxStamina {
		p.BaseInfo.Stamina = p.BaseInfo.MaxStamina
	}
	if p.BaseInfo.Energy > p.BaseInfo.MaxEnergy {
		p.BaseInfo.Energy = p.BaseInfo.MaxEnergy
	}
	// 更新HP上限
	p.BaseInfo.MaxHP = ac.BattleAttrs[AttrHP]
	if p.BaseInfo.HPCap > p.BaseInfo.MaxHP {
		p.BaseInfo.HPCap = p.BaseInfo.MaxHP
	}
	if p.BaseInfo.HP > p.BaseInfo.HPCap {
		p.BaseInfo.HP = p.BaseInfo.HPCap
	}
	// 更新MP上限
	p.BaseInfo.MaxMP = ac.BattleAttrs[AttrMana]
	if p.BaseInfo.MP > p.BaseInfo.MaxMP {
		p.BaseInfo.MP = p.BaseInfo.MaxMP
	}

}

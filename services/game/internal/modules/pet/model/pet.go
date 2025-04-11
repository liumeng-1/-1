package model

import (
	"fmt"
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/common/datatable/table"
	"server/services/game/internal/common/utils"

	"server/services/game/internal/pb"

	"time"
)

type PetType int32

// 宠物类型
const (
	//野生
	PetTypeWild PetType = iota + 1
	//宝宝
	PetTypeBaby
	//变异
	PetTypeMutation
	//神兽
	PetTypeGod
)

// 五行
type Element uint8

const (
	// 金
	ElementGold Element = iota
	// 木
	ElementWood
	// 水
	ElementWater
	// 火
	ElementFire
	// 土
	ElementEarth
)
const (
	MaxLoyalty int32 = 100 // 忠诚度上限
)
// 宠物状态
type PetStatus uint8

const (
	PetStatusNormal   PetStatus = iota // 正常
	PetStatusFighting                  // 参战中
	PetStatusStorage                   // 仓库中
	PetStatusWatch                     // 观战中
)

// Pet 宠物结构
type Pet struct {
	// 基本信息
	ID      uint32  `bson:"_id"`
	Name    string  `bson:"name"`     // 名称
	OwnerID uint32  `bson:"owner_id"` // 主人ID
	ModelID int32   `bson:"model_id"` // 造型ID
	Type    PetType `bson:"type"`     // 类型
	Level   int32   `bson:"level"`    // 等级
	Exp     int64   `bson:"exp"`      // 当前经验
	MaxExp  int64   `bson:"max_exp"`  // 升级经验
	DyeID   int32   `bson:"dye_id"`   // 染色ID

	// 资质(基础属性,需要存储)
	BaseAttrs  PetBaseAttrs `bson:"base_attrs"`  // 基础资质
	GrowthRate float32      `bson:"growth_rate"` // 成长率
	Life       int32        `bson:"life"`        // 寿命
	Loyalty    int32        `bson:"loyalty"`     // 忠诚

	// 基础属性(需要存储)
	Attrs     PetAttrs `bson:"attrs"`     // 当前属性
	Potential int32    `bson:"potential"` // 潜能

	// 状态
	Locked     bool    `bson:"locked"`      // 是否加锁
	Element    Element `bson:"element"`     // 五行
	IsWatching bool    `bson:"is_watching"` // 是否正在观战
	IsFighting bool    `bson:"is_fighting"` // 是否正在参战

	// 战斗相关(基础值需要存储)
	HP    int32 `bson:"hp"`     // 当前气血
	MaxHP int32 `bson:"max_hp"` // 气血上限
	MP    int32 `bson:"mp"`     // 当前魔法
	MaxMP int32 `bson:"max_mp"` // 魔法上限

	// 技能相关
	Skills       []int32 `bson:"skills"`        // 技能列表
	DefaultSkill int32   `bson:"default_skill"` // 默认技能
	Spirit       int32   `bson:"spirit"`        // 灵性
	Trait        int32   `bson:"trait"`         // 特性
	TraitRate    int32   `bson:"trait_rate"`    // 特性触发几率

	// 内丹
	Dans         []PetDan `bson:"dans"`           // 内丹列表
	MaxDanCount  int32    `bson:"max_dan_count"`  // 最大内丹数量
	UsedDanSlots int32    `bson:"used_dan_slots"` // 已用内丹槽

	// 装备
	Equips        map[int32]int32 `bson:"equips"`       // 装备列表
	HasOrnamentOn bool            `bson:"has_ornament"` // 是否有饰品

	// 道具使用次数
	ItemUsage map[string]uint32 `bson:"item_usage"` // 道具使用次数

	// 染色相关
	ColorScheme int32    `bson:"color_scheme"` // 染色方案
	ColorGroup  [3]int32 `bson:"color_group"`  // 染色组[2]

	// 进阶相关
	Advanced      bool          `bson:"advanced"` // 是否进阶
	AdvancedAttrs AdvancedAttrs `bson:"advanced_attrs"`

	// 时间相关
	CreatedAt time.Time `bson:"created_at"` // 创建时间

	// 计算属性(不存储数据库)
	CombatAttrs *PetCombatAttrs `bson:"combat_attrs"` // 战斗属性(计算值)

	// 仓库相关
	InStorage bool `bson:"in_storage"` // 是否在仓库中
}

// PetBaseAttrs 宠物基础资质(存储)
type PetBaseAttrs struct {
	Attack  int32 `bson:"attack"`  // 攻击资质
	Defense int32 `bson:"defense"` // 防御资质
	Health  int32 `bson:"health"`  // 体力资质
	Magic   int32 `bson:"magic"`   // 法术资质
	Speed   int32 `bson:"speed"`   // 速度资质
	Dodge   int32 `bson:"dodge"`   // 闪躲资质
}

// PetAttrs 宠物基础属性(存储)
type PetAttrs struct {
	Strength  int32 `bson:"strength"`  // 力量
	Agility   int32 `bson:"agility"`   // 敏捷
	Vitality  int32 `bson:"vitality"`  // 体质
	Magic     int32 `bson:"magic"`     // 魔力
	Endurance int32 `bson:"endurance"` // 耐力
}

// PetCombatAttrs 宠物战斗属性(计算值,不存储)
type PetCombatAttrs struct {
	//命中(等于伤害)
	Hit int32 `bson:"hit"`
	//伤害
	Damage int32 `bson:"damage"`
	//灵力
	Spirit int32 `bson:"spirit"`
	//防御
	Defense int32 `bson:"defense"`
	//速度
	Speed int32 `bson:"speed"`
	//躲闪
	Dodge int32 `bson:"dodge"`
}

// PetDan 宠物内丹
type PetDan struct {
	ID    int32 `bson:"id"`    // 内丹ID
	Level int32 `bson:"level"` // 内丹等级
}

// AdvancedAttrs 进阶属性
type AdvancedAttrs struct {
	Strength  int32 `bson:"strength"`  // 进阶力量
	Agility   int32 `bson:"agility"`   // 进阶敏捷
	Vitality  int32 `bson:"vitality"`  // 进阶体质
	Magic     int32 `bson:"magic"`     // 进阶魔力
	Endurance int32 `bson:"endurance"` // 进阶耐力
}

func NewPet(id uint32, ownerID uint32, modelID int32, petType PetType, level int32) (*Pet, error) {
	if modelID <= 0 {
		return nil, fmt.Errorf("宠物模型ID非法")
	}
	if petType < 0 || petType > 3 {
		return nil, fmt.Errorf("宠物类型非法")
	}
	if level <= 0 {
		return nil, fmt.Errorf("宠物等级非法")
	}

	// 2. 获取宠物配置
	conf := table.Pet.GetByID(modelID)
	if conf == nil {
		return nil, fmt.Errorf("宠物配置不存在")
	}

	// 3. 创建宠物
	pet := &Pet{
		ModelID:   modelID,
		Type:      petType,
		Level:     level,
		OwnerID:   ownerID,
		Name:      conf.Name,
		Loyalty:   80,
		Life:      utils.RandInt32(5000, 10000),
		Spirit:    0, // 默认灵性为0
		Locked:    false,
		MaxHP:     0, // 后续刷新属性时计算
		MaxMP:     0, // 后续刷新属性时计算
		Skills:    make([]int32, 0),
		Dans:      make([]PetDan, 0),
		Equips:    make(map[int32]int32),
		ItemUsage: make(map[string]uint32),
	}

	// 4. 设置内丹格子上限
	if petType == 3 { // 神兽
		pet.MaxDanCount = 3
	} else {
		pet.MaxDanCount = int32(conf.FightingLevel / 35)
		if pet.MaxDanCount > 5 { // 普通宠物最多5个格子
			pet.MaxDanCount = 5
		}
	}

	// 5. 设置潜能
	if petType == 0 { // 野怪
		pet.Potential = 0
	} else {
		pet.Potential = level * 5
	}

	// 6. 设置五维属性
	pet.Attrs = generateBaseAttrs(petType, level)

	// 7. 设置资质属性
	pet.BaseAttrs = generateQualification(petType, conf)

	// 8. 设置成长率
	pet.GrowthRate = generateGrowthRate(conf)

	// TODO: 9. 设置技能
	// TODO: 10. 设置染色方案和染色组
	pet.Element = Element(utils.RandInt32(0, 4)) // 0-4分别对应金木水火土

	// 11. 设置创建时间
	pet.CreatedAt = time.Now()
	pet.RefreshAttrs()
	return pet, nil

}

// generateBaseAttrs 生成基础属性
func generateBaseAttrs(petType PetType, level int32) PetAttrs {
	attrs := PetAttrs{}

	switch petType {
	case 0: // 野怪
		attrs.Strength = 10 + utils.RandInt32(level, level*3) + utils.RandInt32(-10, 20)
		attrs.Magic = 10 + utils.RandInt32(level, level*3) + utils.RandInt32(-10, 20)
		attrs.Vitality = 10 + utils.RandInt32(level, level*3) + utils.RandInt32(-10, 20)
		attrs.Agility = 10 + utils.RandInt32(level, level*3) + utils.RandInt32(-10, 20)
		attrs.Endurance = 10 + utils.RandInt32(level, level*3) + utils.RandInt32(-10, 20)
	case 1: // 宝宝
		baseAttr := 20 + level*5
		attrs.Strength = baseAttr
		attrs.Magic = baseAttr
		attrs.Vitality = baseAttr
		attrs.Agility = baseAttr
		attrs.Endurance = baseAttr
	case 2: // 变异
		baseAttr := 30 + level*5
		attrs.Strength = baseAttr
		attrs.Magic = baseAttr
		attrs.Vitality = baseAttr
		attrs.Agility = baseAttr
		attrs.Endurance = baseAttr
	case 3: // 神兽
		baseAttr := 40 + level*5
		attrs.Strength = baseAttr
		attrs.Magic = baseAttr
		attrs.Vitality = baseAttr
		attrs.Agility = baseAttr
		attrs.Endurance = baseAttr
	}

	return attrs
}

// generateQualification 生成资质属性
func generateQualification(petType PetType, conf *entity.PetEntity) PetBaseAttrs {
	// 获取资质加成系数
	ratio := float32(1.0)
	if petType == PetTypeMutation { // 变异
		ratio = 1.05
	}

	// 生成资质(固定值*0.75到固定值之间随机)
	attrs := PetBaseAttrs{
		Attack:  randQualification(conf.Attack, ratio),
		Defense: randQualification(conf.Defense, ratio),
		Health:  randQualification(conf.Health, ratio),
		Magic:   randQualification(conf.Magic, ratio),
		Speed:   randQualification(conf.Speed, ratio),
		Dodge:   randQualification(conf.Dodge, ratio),
	}

	return attrs
}

// generateGrowthRate 生成成长率
func generateGrowthRate(conf *entity.PetEntity) float32 {
	// 在最小值和最大值之间生成随机成长率
	growth := utils.RandFloat32(conf.GrowthRateMin, conf.GrowthRateMax)

	// 保留3位小数,如果第3位是0则只保留2位
	growth = float32(int32(growth*1000)) / 1000
	if int32(growth*1000)%10 == 0 {
		growth = float32(int32(growth*100)) / 100
	}

	return growth
}

// randQualification 生成随机资质
func randQualification(baseValue int32, ratio float32) int32 {
	min := float32(baseValue) * 0.75
	max := float32(baseValue)
	return int32(utils.RandFloat32(min, max) * ratio)
}

// hasSkill 检查是否已学习技能
func (p *Pet) HasSkill(skillID int32) bool {
	for _, id := range p.Skills {
		if id == skillID {
			return true
		}
	}
	return false
}

// 检查内丹
func (p *Pet) HasDan(danID int32) bool {
	for _, dan := range p.Dans {
		if dan.ID == danID {
			return true
		}
	}
	return false
}

// 可以开启的最大内丹数量
func (p *Pet) GetMaxDanCount() int32 {
	var maxCount int32 = 5
	if p.Type == PetTypeGod {
		maxCount = 6
	}
	return maxCount
}

// levelUp 升级处理
func (p *Pet) LevelUp(calculateMaxExp func(level int32) int64) {

	// 保留溢出经验
	p.Exp -= p.MaxExp
	// 属性增加
	p.Attrs.Strength++
	p.Attrs.Magic++
	p.Attrs.Vitality++
	p.Attrs.Agility++
	p.Attrs.Endurance++
	// 升级
	p.Level++
	maxExp := calculateMaxExp(p.Level)

	p.MaxExp = maxExp
	p.Loyalty = MaxLoyalty // 升级时忠诚度满

	// 回复状态
	p.HP = p.MaxHP
	p.MP = p.MaxMP
	p.Loyalty = MaxLoyalty
	// 增加潜能点
	p.Potential += 5 + p.Spirit*2

}

// ResetAttrs 重置属性点
func (p *Pet) ResetAttrs() {
	// 根据宠物类型设置基础属性
	baseAttr := int32(0) // 默认基础属性
	switch p.Type {
	case PetTypeMutation: // 变异
		baseAttr = p.Level + 30
	case PetTypeGod: // 神兽
		baseAttr = p.Level + 40
	default: // 普通宠物
		baseAttr = p.Level + 20
	}
	p.Attrs = PetAttrs{
		Strength:  baseAttr, // 普通宠物五维属性 = 等级+20
		Magic:     baseAttr,
		Vitality:  baseAttr,
		Agility:   baseAttr,
		Endurance: baseAttr,
	}
	// 计算潜能
	p.Potential = p.Level*5 + p.Spirit*2
}

// GetHealCost 计算治疗费用
func (p *Pet) GetHealCost(healType int32) int64 {
	switch healType {
	case 1: // 恢复气血魔法
		hpDiff := p.MaxHP - p.HP
		mpDiff := p.MaxMP - p.MP
		return int64(float32(hpDiff)*0.8 + float32(mpDiff)*1.5)
	case 2: // 恢复忠诚
		loyaltyDiff := MaxLoyalty - p.Loyalty
		return int64(float32(loyaltyDiff) * 60)
	case 3: // 全部恢复
		hpDiff := p.MaxHP - p.HP
		mpDiff := p.MaxMP - p.MP
		loyaltyDiff := MaxLoyalty - p.Loyalty
		return int64(float32(hpDiff)*0.8 + float32(mpDiff)*1.5 + float32(loyaltyDiff)*60)
	default:
		return 0
	}
}

// AddPoints 分配属性点
func (p *Pet) AddPoints(points [5]int32) {
	// 3. 分配属性点
	p.Attrs.Strength += points[0]
	p.Attrs.Magic += points[1]
	p.Attrs.Vitality += points[2]
	p.Attrs.Agility += points[3]
	p.Attrs.Endurance += points[4]
	// 4. 扣除潜能
	p.Potential -= points[0] + points[1] + points[2] + points[3] + points[4]
}

// ToPB 转换为PB消息
func (p *Pet) ToProto() *pb.PetInfo {
	return &pb.PetInfo{
		Id:      p.ID,
		Name:    p.Name,
		OwnerId: p.OwnerID,
		ModelId: p.ModelID,
		Type:    int32(p.Type),
		Level:   p.Level,
		Exp:     p.Exp,
		MaxExp:  p.MaxExp,
		DyeId:   p.DyeID,

		// 资质
		BaseAttrs: &pb.PetBaseAttrs{
			Attack:  p.BaseAttrs.Attack,
			Defense: p.BaseAttrs.Defense,
			Health:  p.BaseAttrs.Health,
			Magic:   p.BaseAttrs.Magic,
			Speed:   p.BaseAttrs.Speed,
			Dodge:   p.BaseAttrs.Dodge,
		},
		GrowthRate: p.GrowthRate,
		Life:       p.Life,
		Loyalty:    p.Loyalty,

		// 基础属性
		Attrs: &pb.PetAttrs{
			Strength:  p.Attrs.Strength,
			Agility:   p.Attrs.Agility,
			Vitality:  p.Attrs.Vitality,
			Magic:     p.Attrs.Magic,
			Endurance: p.Attrs.Endurance,
		},
		Potential: p.Potential,

		// 状态
		Locked:     p.Locked,
		Element:    int32(p.Element),
		IsWatching: p.IsWatching,
		IsFighting: p.IsFighting,

		// 战斗相关
		Hp:    p.HP,
		MaxHp: p.MaxHP,
		Mp:    p.MP,
		MaxMp: p.MaxMP,

		// 技能相关
		Skills:       p.Skills,
		DefaultSkill: p.DefaultSkill,
		Spirit:       p.Spirit,
		Trait:        p.Trait,
		TraitRate:    p.TraitRate,

		// 内丹
		Dans:         toPBDans(p.Dans),
		MaxDanCount:  p.MaxDanCount,
		UsedDanSlots: p.UsedDanSlots,

		// 装备
		Equips:      p.Equips,
		HasOrnament: p.HasOrnamentOn,

		// 染色相关
		ColorScheme: p.ColorScheme,
		ColorGroup:  []int32{p.ColorGroup[0], p.ColorGroup[1], p.ColorGroup[2]},

		// 进阶相关
		Advanced: p.Advanced,
		AdvancedAttrs: &pb.AdvancedAttrs{
			Strength:  p.AdvancedAttrs.Strength,
			Agility:   p.AdvancedAttrs.Agility,
			Vitality:  p.AdvancedAttrs.Vitality,
			Magic:     p.AdvancedAttrs.Magic,
			Endurance: p.AdvancedAttrs.Endurance,
		},
	}
}

// 转换内丹列表
func toPBDans(dans []PetDan) []*pb.PetDanInfo {
	pbDans := make([]*pb.PetDanInfo, len(dans))
	for i, dan := range dans {
		pbDans[i] = &pb.PetDanInfo{
			Id:    dan.ID,
			Level: dan.Level,
		}
	}
	return pbDans
}

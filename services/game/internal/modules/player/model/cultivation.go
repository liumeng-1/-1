package model

// CultivationCategory 修炼类型
type CultivationCategory uint8

const (
	CategoryAttack   CultivationCategory = iota // 攻击修炼
	CategoryMagic                               // 法术修炼
	CategoryDefense                             // 防御修炼
	CategoryMagicDef                            // 法抗修炼
	CategoryHunt                                // 猎术修炼
)

// Cultivation 修炼基本数据结构
type Cultivation struct {
	Level      int32 `bson:"level"`      // 修炼等级
	Experience int32 `bson:"experience"` // 当前经验
	MaxLevel   int32 `bson:"max_level"`  // 上限等级
}

// RoleCultivation 角色修炼基础结构
type RoleCultivation struct {
	// 修炼数据数组，索引对应CultivationCategory的值
	// 0:攻击，1:法术，2:防御，3:法抗，4:猎术
	Cultivations [5]Cultivation            `bson:"cultivations"` // 各类型修炼数据
	Current      CultivationCategory `bson:"current"`      // 当前修炼类型
}

// PlayerCultivation 玩家修炼系统
type PlayerCultivation struct {
	Player RoleCultivation `bson:"player"` // 人物修炼
	Pet    RoleCultivation `bson:"pet"`    // 宠物修炼
}

// NewPlayerCultivation 创建玩家修炼系统
func NewPlayerCultivation() *PlayerCultivation {
	return &PlayerCultivation{
		Player: RoleCultivation{
			Cultivations: [5]Cultivation{
				{Level: 1, Experience: 0, MaxLevel: 7},
				{Level: 1, Experience: 0, MaxLevel: 7},
				{Level: 1, Experience: 0, MaxLevel: 7},
				{Level: 1, Experience: 0, MaxLevel: 7},
				{Level: 1, Experience: 0, MaxLevel: 7},
			},
			Current: CategoryAttack,
		},
		Pet: RoleCultivation{
			Cultivations: [5]Cultivation{
				{Level: 1, Experience: 0, MaxLevel: 7},
				{Level: 1, Experience: 0, MaxLevel: 7},
				{Level: 1, Experience: 0, MaxLevel: 7},
				{Level: 1, Experience: 0, MaxLevel: 7},
				{Level: 0, Experience: 0, MaxLevel: 0},
			},
			Current: CategoryAttack,
		},
	}
}

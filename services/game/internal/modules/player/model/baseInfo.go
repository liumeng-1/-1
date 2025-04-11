package model

import (
	"server/services/game/internal/modules/player/config"
	"server/services/game/internal/pb"
)

// Map 地图数据
type BaseInfo struct {
	Level      uint32   `bson:"level"`        // 等级
	Sex        SexType  `bson:"sex"`          // 性别
	Race       RaceType `bson:"race"`         // 种族
	HP         uint32   `bson:"hp"`           // 当前气血
	HPCap      uint32   `bson:"hp_cap"`       // 气血上限
	MaxHP      uint32   `bson:"max_hp"`       // 最大气血
	MP         uint32   `bson:"mp"`           // 当前魔法
	MaxMP      uint32   `bson:"max_mp"`       // 最大魔法
	SP         uint32   `bson:"sp"`           // 当前愤怒
	MaxSP      uint32   `bson:"max_sp"`       // 愤怒上限
	CurrentExp uint64   `bson:"current_exp"`  // 当前经验
	LevelUpExp uint64   `bson:"level_up_exp"` // 升级经验
	GainedExp  uint64   `bson:"gained_exp"`   // 获得经验

	Popularity         uint32     `bson:"popularity"`          // 人气
	GuildID            uint32     `bson:"guild_id"`            // 帮派ID
	GuildName          string     `bson:"guild_name"`          // 帮派名称
	GuildContribution  uint32     `bson:"guild_contribution"`  // 帮派贡献
	School             SchoolType `bson:"school"`              // 0表示无门派
	SchoolContribution uint32     `bson:"school_contribution"` // 门派贡献
	// 活力相关
	Stamina        uint32 `bson:"stamina"`         // 当前活力
	MaxStamina     uint32 `bson:"max_stamina"`     // 活力上限
	ReserveStamina uint32 `bson:"reserve_stamina"` // 储备活力 上限的1/4

	// 体力相关
	Energy        uint32 `bson:"energy"`         // 当前体力
	MaxEnergy     uint32 `bson:"max_energy"`     // 体力上限
	ReserveEnergy uint32 `bson:"reserve_energy"` // 储备体力最大值上限的1/4
	Strength      uint32 `bson:"strength"`       // 力量
	Agility       uint32 `bson:"agility"`        // 敏捷
	Constitution  uint32 `bson:"constitution"`   // 体质
	MagicPower    uint32 `bson:"magic_power"`    // 魔力
	Endurance     uint32 `bson:"endurance"`      // 耐力
	Potential     uint32 `bson:"potential"`      // 潜能

}

func NewBaseInfo(modelInfo *ModelInfo, cfg *config.Config) *BaseInfo {
	return &BaseInfo{
		Level: 0,
		HP:    200,
		HPCap: 200,
		MaxHP: 200,
		MP:    200,
		MaxMP: 200,
		// 愤怒相关
		SP:    0,
		MaxSP: 150,
		// 活力相关
		Stamina:    10,
		MaxStamina: 10,
		// 体力相关
		Energy:         10,
		MaxEnergy:      10,
		ReserveStamina: 0,
		ReserveEnergy:  0,

		Strength:     InitialStats[modelInfo.Race][0],
		Agility:      InitialStats[modelInfo.Race][1],
		Constitution: InitialStats[modelInfo.Race][2],
		MagicPower:   InitialStats[modelInfo.Race][3],
		Endurance:    InitialStats[modelInfo.Race][4],
		Potential:    5,
		Sex:          modelInfo.Sex,
		Race:         modelInfo.Race,
		CurrentExp:   cfg.Exp,
		LevelUpExp:   cfg.LevelExpTable[0],
		GainedExp:    0,
	}
}
func (m *BaseInfo) ToProto() *pb.BaseInfo {
	return &pb.BaseInfo{
		CurrentExp:         m.CurrentExp,
		LevelUpExp:         m.LevelUpExp,
		Popularity:         m.Popularity,
		GuildName:          m.GuildName,
		GuildContribution:  m.GuildContribution,
		SchoolContribution: m.SchoolContribution,
		Stamina:            m.Stamina,
		MaxStamina:         m.MaxStamina,
		Energy:             m.Energy,
		MaxEnergy:          m.MaxEnergy,
		Potential:          m.Potential,
		ReserveEnergy:      m.ReserveEnergy,
		ReserveStamina:     m.ReserveStamina,
	}

}

// 初始属性(体质,魔力,力量,耐力,敏捷)
var (
	InitialStats = map[RaceType][5]uint32{
		// 人族
		RaceHuman: {10, 10, 10, 10, 10},
		// 魔族
		RaceDemon: {11, 8, 12, 8, 11},
		// 仙族
		RaceGod: {11, 12, 12, 10, 5},
	}
)

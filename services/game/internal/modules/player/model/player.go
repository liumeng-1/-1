package model

import (
	"server/services/game/internal/modules/player/config"
	"server/services/game/internal/pb"
	"sync"
	"time"
)

// 种族类型
type RaceType uint8

const (
	RaceHuman RaceType = iota + 1 // 人族
	RaceDemon                     // 魔族
	RaceGod                       // 仙族
)

// 性别定义
type SexType uint8

const (
	SexMale   SexType = iota + 1 // 男
	SexFemale                    // 女
)

// 门派定义
type SchoolType uint8

const (
	SchoolNone        SchoolType = iota // 无门派
	SchoolDatang                        // 大唐官府
	SchoolHuasheng                      // 化生寺
	SchoolNvercun                       // 女儿村
	SchoolFangcun                       // 方寸山
	SchoolShenmulin                     // 神木林
	SchoolTianjicheng                   // 天机城
	SchoolYincaodi                      // 阴曹地府
	SchoolMowang                        // 魔王寨
	SchoolShituo                        // 狮驼岭
	SchoolPansidong                     // 盘丝洞
	SchoolWudi                          // 无底洞
	SchoolNvba                          // 女魃墓
	SchoolTianong                       // 天宫
	SchoolWuzhuang                      // 五庄观
	SchoolLonggong                      // 龙宫
	SchoolPutuo                         // 普陀山
	SchoolLingbo                        // 凌波城
	SchoolHuashan                       // 花果山
)

// 门派名称
var SchoolName = map[SchoolType]string{
	SchoolNone:        "无门派",
	SchoolDatang:      "大唐官府",
	SchoolHuasheng:    "化生寺",
	SchoolNvercun:     "女儿村",
	SchoolFangcun:     "方寸山",
	SchoolShenmulin:   "神木林",
	SchoolTianjicheng: "天机城",
	SchoolYincaodi:    "阴曹地府",
	SchoolMowang:      "魔王寨",
	SchoolShituo:      "狮驼岭",
	SchoolPansidong:   "盘丝洞",
	SchoolWudi:        "无底洞",
	SchoolNvba:        "女魃墓",
	SchoolTianong:     "天宫",
	SchoolWuzhuang:    "五庄观",
	SchoolLonggong:    "龙宫",
	SchoolPutuo:       "普陀山",
	SchoolLingbo:      "凌波城",
	SchoolHuashan:     "花果山",
}

// ModelInfo 角色模型信息
type ModelInfo struct {
	ID   int32    // 模型ID
	Name string   // 模型名称
	Sex  SexType  // 性别
	Race RaceType // 种族
}

// GetModelInfo 获取角色模型信息
func GetModelInfo(modelID int32) *ModelInfo {
	// 角色模型信息映射
	modelInfos := map[int32]*ModelInfo{
		1:  {ID: 1, Name: "逍遥生", Sex: SexMale, Race: RaceHuman},
		2:  {ID: 2, Name: "剑侠客", Sex: SexMale, Race: RaceHuman},
		3:  {ID: 3, Name: "飞燕女", Sex: SexFemale, Race: RaceHuman},
		4:  {ID: 4, Name: "英女侠", Sex: SexFemale, Race: RaceHuman},
		5:  {ID: 5, Name: "偃无师", Sex: SexMale, Race: RaceHuman},
		6:  {ID: 6, Name: "巫蛮儿", Sex: SexFemale, Race: RaceHuman},
		7:  {ID: 7, Name: "巨魔王", Sex: SexMale, Race: RaceDemon},
		8:  {ID: 8, Name: "虎头怪", Sex: SexMale, Race: RaceDemon},
		9:  {ID: 9, Name: "狐美人", Sex: SexFemale, Race: RaceDemon},
		10: {ID: 10, Name: "骨精灵", Sex: SexFemale, Race: RaceDemon},
		11: {ID: 11, Name: "杀破狼", Sex: SexMale, Race: RaceDemon},
		12: {ID: 12, Name: "鬼潇潇", Sex: SexFemale, Race: RaceDemon},
		13: {ID: 13, Name: "神天兵", Sex: SexMale, Race: RaceGod},
		14: {ID: 14, Name: "龙太子", Sex: SexMale, Race: RaceGod},
		15: {ID: 15, Name: "舞天姬", Sex: SexFemale, Race: RaceGod},
		16: {ID: 16, Name: "玄彩娥", Sex: SexFemale, Race: RaceGod},
		17: {ID: 17, Name: "羽灵神", Sex: SexMale, Race: RaceGod},
		18: {ID: 18, Name: "桃夭夭", Sex: SexFemale, Race: RaceGod},
	}
	return modelInfos[modelID]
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

// TitleInfo 称谓信息
type TitleInfo struct {
	ID         int32     `bson:"id"`          // 称谓ID
	CreateTime time.Time `bson:"create_time"` // 获得时间
}

// TitleEffect 称谓特效
type TitleEffect struct {
	ID         int32     `bson:"id"`          // 特效ID
	CreateTime time.Time `bson:"create_time"` // 获得时间
	ExpireTime time.Time `bson:"expire_time"` // 过期时间
}

// 境界状态
type BoundaryType uint8

const (
	BoundaryNone      BoundaryType = iota // 无状态
	BoundaryAscending                     // 飞升
	BoundaryTrials                        // 渡劫
	BoundaryHuaSheng                      // 化圣
)

type EffectType uint8

const (
	//升级
	EffectTypeLevelUp EffectType = iota + 1
	//加血
	EffectTypeAddHp
	//加蓝
	EffectTypeAddMp
)

// Map 地图数据
type Map struct {
	MapID     int32 `bson:"map_id"`    // 当前地图ID
	PosX      int32 `bson:"pos_x"`     // X坐标
	PosY      int32 `bson:"pos_y"`     // Y坐标
	Direction int32 `bson:"direction"` // 方向
}

// Player 玩家基础信息
type Player struct {
	sync.RWMutex `bson:"-"` // 添加忽略标签
	ID           uint32     `bson:"_id"`          // 玩家ID
	AccountID    uint32     `bson:"account_id"`   // 账号ID
	Level        uint32     `bson:"level"`        // 等级
	School       SchoolType `bson:"school"`       // 0表示无门派
	Sex          SexType    `bson:"sex"`          // 性别
	Popularity   uint32     `bson:"popularity"`   // 人气
	Race         RaceType   `bson:"race"`         // 种族
	Contribution uint32     `bson:"contribution"` // 门派贡献
	GuildID      uint32     `bson:"guild_id"`     // 帮派ID

	// 经验相关
	Current uint64 `bson:"current"` // 当前经验
	Next    uint64 `bson:"next"`    // 升级经验
	GainExp uint64 `bson:"total"`   // 获得经验

	Strength     uint32 `bson:"strength"`     // 力量
	Agility      uint32 `bson:"agility"`      // 敏捷
	Constitution uint32 `bson:"constitution"` // 体质
	MagicPower   uint32 `bson:"magic_power"`  // 魔力
	Endurance    uint32 `bson:"endurance"`    // 耐力
	Potential    uint32 `bson:"potential"`    // 潜能

	// 潜能相关道具
	PotentialFruit uint32 `bson:"potential_fruit"` // 潜能果数量
	MoonCake       uint32 `bson:"moon_cake"`       // 月饼数量

	MaxHP uint32 `bson:"max_hp"` // 最大气血
	HPCap uint32 `bson:"hp_cap"` // 气血上限
	HP    uint32 `bson:"hp"`     // 当前气血
	MaxMP uint32 `bson:"max_mp"` // 最大魔法
	MP    uint32 `bson:"mp"`     // 当前魔法

	// 愤怒相关
	Rage    uint32 `bson:"rage"`     // 当前愤怒
	MaxRage uint32 `bson:"max_rage"` // 愤怒上限

	// 活力相关
	Stamina    uint32 `bson:"stamina"`     // 当前活力
	MaxStamina uint32 `bson:"max_stamina"` // 活力上限

	// 体力相关
	Energy    uint32 `bson:"energy"`     // 当前体力
	MaxEnergy uint32 `bson:"max_energy"` // 体力上限

	// 货币系统
	Silver     uint64 `bson:"silver"`      // 银子(日常任务获得)
	SaveSilver uint64 `bson:"save_silver"` // 存银(银子存储)
	Reserve    uint64 `bson:"reserve"`     // 储备金(帮派/家族储备)

	// 境界状态
	Boundary BoundaryType `bson:"boundary"` // 境界状态
	// 子系统
	Map         Map                `bson:"map"`          // 地图数据
	Skill       *PlayerSkills      `bson:"skill"`        // 技能系统
	Cultivation *PlayerCultivation `bson:"cultivation"`  // 修炼系统
	Display     *Display           `bson:"display"`      // 当前显示
	Meridian    *Meridian          `bson:"meridian"`     // 奇经八脉
	Formations  [11]bool           `bson:"formations"`   // 阵法系统
	TeamLogoID  map[int32]bool     `bson:"team_logo_id"` // 队伍队标
	Titles      []TitleInfo        `bson:"titles"`       // 拥有的称谓列表
	TitleEffects []TitleEffect      `bson:"title_effects"` // 特效列表
	// 时间相关
	CreateAt   time.Time `bson:"create_at"`   // 创建时间
	LoginAt    time.Time `bson:"login_at"`    // 登录时间
	LogoutAt   time.Time `bson:"logout_at"`   // 登出时间
	OnlineTime int64     `bson:"online_time"` // 在线时长(秒)
	IsMuted    bool      `bson:"is_muted"`    // 是否禁言
	// 动态计算字段
	Attr *Attr `bson:"-"` // 动态计算字段不需要持久化
}

// NewPlayer 创建新玩家
func NewPlayer(id uint32, accountID uint32, name string, modelInfo *ModelInfo, cfg *config.Config) *Player {
	now := time.Now()
	return &Player{
		ID:        id,
		AccountID: accountID,
		Level:     cfg.Level,
		School:    SchoolNone, // 初始无门派
		Sex:       modelInfo.Sex,
		Race:      modelInfo.Race,
		CreateAt:  now,
		LoginAt:   now,

		// 基础属性根据种族初始化
		Strength:     InitialStats[modelInfo.Race][0],
		Agility:      InitialStats[modelInfo.Race][1],
		Constitution: InitialStats[modelInfo.Race][2],
		MagicPower:   InitialStats[modelInfo.Race][3],
		Endurance:    InitialStats[modelInfo.Race][4],
		Potential:    cfg.Level * 5,

		// 战斗资源
		HP:    100,
		HPCap: 100,
		MaxHP: 100,
		MP:    80,
		MaxMP: 80,

		// 愤怒相关
		Rage:    0,
		MaxRage: 150,

		// 活力相关
		Stamina:    10,
		MaxStamina: 10,

		// 体力相关
		Energy:    10,
		MaxEnergy: 10,

		// 经验相关
		Current: cfg.Exp,
		Next:    cfg.LevelExpTable[cfg.Level-1],
		GainExp: 0,

		// 货币系统
		Silver:     cfg.Silver,
		SaveSilver: 0,
		Reserve:    cfg.Reserve,

		// 地图数据
		Map: Map{
			MapID:     cfg.Map, // 新手村
			PosX:      cfg.PosX,
			PosY:      cfg.PosY,
			Direction: 0,
		},
		Skill:       NewPlayerSkills(),
		Display:     NewDisplay(name, cfg.Title, modelInfo.ID),
		Titles:      []TitleInfo{{ID: cfg.Title, CreateTime: time.Now()}},
		TitleEffects: []TitleEffect{},
		Meridian:    NewMeridian(),
		// 阵法系统
		Formations: [11]bool{true, false, false, false, false, false, false, false, false, false, false},
		// 境界状态
		Boundary: BoundaryNone,
		// 修炼系统
		Cultivation: NewPlayerCultivation(),
		// 时间相关
		LogoutAt:   now,
		OnlineTime: 0,
		Attr:       NewAttr(),
		TeamLogoID: map[int32]bool{},
	}
}

type PlayerModel interface {
	GetIsMuted() bool
	GetLevel() uint32
	GetName() string
	GetSchoolID() SchoolType
	GetGuildID() uint32
	ToPlayerDisplayInfo() *pb.PlayerDisplayInfo
}

// CalculateNextLevelExp 计算下一级所需经验
func CalculateNextLevelExp(level int32) int32 {
	// 使用数学公式直接计算，避免循环
	return 110 + level*20 + 20*level*(level+1)/2
}

// ToPlayerDisplayInfo 转换为玩家显示信息
func (p *Player) ToPlayerDisplayInfo() *pb.PlayerDisplayInfo {
	return &pb.PlayerDisplayInfo{
		Id:             p.ID,
		Name:           p.Display.Name,
		NameColor:      p.Display.NameColor,
		Level:          p.Level,
		School:         int32(p.School),
		RoleModel:      p.Display.RoleModel,
		WeaponModel:    p.Display.WeaponModel,
		FashionModel:   p.Display.FashionModel,
		AuraModel:      p.Display.AuraModel,
		FootprintModel: p.Display.FootprintModel,
		TitleId:        p.Display.Title,
		TitleEffectId:  p.Display.TitleEffect,
		MountModel:     p.Display.MountModel,
		ColorScheme:    p.Display.ColorScheme[:],
	}
}

// 是否禁言
func (p *Player) GetIsMuted() bool {
	p.RLock()
	defer p.RUnlock()
	return p.IsMuted
}
func (p *Player) GetLevel() uint32 {
	p.RLock()
	defer p.RUnlock()
	return p.Level
}
func (p *Player) GetName() string {
	p.RLock()
	defer p.RUnlock()
	return p.Display.Name
}
func (p *Player) GetSchoolID() SchoolType {
	p.RLock()
	defer p.RUnlock()
	return p.School
}
func (p *Player) GetGuildID() uint32 {
	p.RLock()
	defer p.RUnlock()
	return p.GuildID
}

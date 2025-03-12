package model

import (
	"time"
)

// GuildRole 帮派职位
type GuildRole string

const (
	GuildRoleMaster GuildRole = "帮主"
	GuildRoleDeputy GuildRole = "副帮主"
	GuildRoleMember GuildRole = "帮众"
)
// GuildBuilding 帮派建筑
type GuildBuilding struct {
	Count int32 `bson:"count"` // 数量
	Exp   int32 `bson:"exp"`   // 当前经验
}
// Guild 帮派
type Guild struct {
	ID             uint32                       `bson:"_id"`             // 帮派ID
	Name           string                       `bson:"name"`            // 帮派名称
	Announce       string                       `bson:"announce"`        // 公告
	Level          int32                        `bson:"level"`           // 帮派等级
	Founder        string                       `bson:"founder"`         // 创始人
	Master         string                       `bson:"master"`          // 现任帮主
	Deputy         string                       `bson:"deputy"`          // 副帮主
	MemberLimit    int32                        `bson:"member_limit"`    // 成员上限
	MemberCount    int32                        `bson:"member_count"`    // 当前成员数
	Prosperity     int32                        `bson:"prosperity"`      // 繁荣度
	Fund           int64                        `bson:"fund"`            // 帮派资金
	FundLimit      int64                        `bson:"fund_limit"`      // 帮派资金上限
	Material       int32                        `bson:"material"`        // 帮派资材
	MaterialLimit  int32                        `bson:"material_limit"`  // 帮派资材上限
	CreateTime     int64                        `bson:"create_time"`     // 创建时间
	Members        []*GuildMember               `bson:"members"`         // 成员列表
	Applicants     []*GuildMember               `bson:"applicants"`      // 申请列表
	Buildings      map[string]*GuildBuilding    `bson:"buildings"`       // 帮派建筑
	BattleWins     int32                        `bson:"battle_wins"`     // 帮战胜利次数
	Research       int32                        `bson:"research"`        // 研究力
	Training       int32                        `bson:"training"`        // 训练力
	Action         int32                        `bson:"action"`          // 行动力
	Popularity     int32                        `bson:"popularity"`      // 人气度
	Stability      int32                        `bson:"stability"`       // 安定度
	Reserve        int64                        `bson:"reserve"`         // 储备金
	MaintainCost   int32                        `bson:"maintain_cost"`   // 维护费
	MaintainTime   string                       `bson:"maintain_time"`   // 维护时间
	MaintainStatus string                       `bson:"maintain_status"` // 维护情况
	Skills         map[string]*GuildSkill       `bson:"skills"`          // 帮派技能
	Cultivation    map[string]*GuildCultivation `bson:"cultivation"`     // 修炼数据
}

// GuildSkill 帮派技能
type GuildSkill struct {
	Current int32 `bson:"current"` // 当前等级
	Limit   int32 `bson:"limit"`   // 上限等级
	Exp     int32 `bson:"exp"`     // 当前经验
}

// GuildCultivation 帮派修炼
type GuildCultivation struct {
	Current int32 `bson:"current"` // 当前等级
	Limit   int32 `bson:"limit"`   // 上限等级
	Exp     int32 `bson:"exp"`     // 当前经验
}

// GuildMember 帮派成员
type GuildMember struct {
	ID           uint32    `bson:"id"`            // 玩家ID
	Name         string    `bson:"name"`          // 玩家名称
	School       string    `bson:"school"`        // 门派
	Account      string    `bson:"account"`       // 账号
	Level        int32     `bson:"level"`         // 等级
	Role         GuildRole `bson:"role"`          // 职务
	Auth         int32     `bson:"auth"`          // 权限等级
	Contrib      int32     `bson:"contrib"`       // 帮贡
	ContribLimit int32     `bson:"contrib_limit"` // 帮贡上限
	Dragon       int32     `bson:"dragon"`        // 青龙
	Business     int32     `bson:"business"`      // 跑商
	Maze         int32     `bson:"maze"`          // 迷宫
	Room         int32     `bson:"room"`          // 厢房
	Battle       int32     `bson:"battle"`        // 帮战
	Online       bool      `bson:"online"`        // 是否在线
	LastTime     int64     `bson:"last_time"`     // 最后在线时间
}

// NewGuild 创建新帮派
func NewGuild(id uint32, name string, founder string) *Guild {
	return &Guild{
		ID:             id,
		Name:           name,
		Founder:        founder,
		Master:         founder,
		Level:          1,
		MemberLimit:    30,
		MemberCount:    1,
		Prosperity:     2000,
		Fund:           1000000,
		FundLimit:      1000000,
		Material:       6000,
		MaterialLimit:  6000,
		CreateTime:     time.Now().Unix(),
		Members:        make([]*GuildMember, 0),
		Applicants:     make([]*GuildMember, 0),
		Buildings:      make(map[string]*GuildBuilding),
		BattleWins:     0,
		Research:       500,
		Training:       500,
		Action:         500,
		Popularity:     1000,
		Stability:      1000,
		Reserve:        0,
		MaintainCost:   1000,
		MaintainTime:   "整点",
		MaintainStatus: "正常维护",
		Skills:         initDefaultSkills(),
		Cultivation:    initDefaultCultivation(),
	}
}

// 初始化默认技能
func initDefaultSkills() map[string]*GuildSkill {
	skills := make(map[string]*GuildSkill)

	// 初始化默认技能数据
	skills["打造技巧"] = &GuildSkill{Current: 140, Limit: 160, Exp: 0}
	skills["暗器技巧"] = &GuildSkill{Current: 160, Limit: 160, Exp: 0}
	skills["健身术"] = &GuildSkill{Current: 100, Limit: 100, Exp: 0}
	skills["养生之道"] = &GuildSkill{Current: 160, Limit: 160, Exp: 0}
	skills["巧匠之术"] = &GuildSkill{Current: 160, Limit: 160, Exp: 0}
	skills["炼金术"] = &GuildSkill{Current: 140, Limit: 160, Exp: 0}
	skills["裁缝技巧"] = &GuildSkill{Current: 140, Limit: 160, Exp: 0}
	skills["淬灵之术"] = &GuildSkill{Current: 140, Limit: 160, Exp: 0}
	skills["追捕技巧"] = &GuildSkill{Current: 160, Limit: 160, Exp: 0}
	skills["逃离技巧"] = &GuildSkill{Current: 160, Limit: 160, Exp: 0}
	skills["熔炼技巧"] = &GuildSkill{Current: 100, Limit: 100, Exp: 0}
	skills["灵石技巧"] = &GuildSkill{Current: 120, Limit: 120, Exp: 0}
	skills["烹饪技巧"] = &GuildSkill{Current: 100, Limit: 100, Exp: 0}
	skills["中药医理"] = &GuildSkill{Current: 100, Limit: 100, Exp: 0}
	skills["冥想"] = &GuildSkill{Current: 160, Limit: 160, Exp: 0}
	skills["强身术"] = &GuildSkill{Current: 80, Limit: 80, Exp: 0}
	skills["强壮"] = &GuildSkill{Current: 40, Limit: 40, Exp: 0}
	skills["神速"] = &GuildSkill{Current: 40, Limit: 40, Exp: 0}

	return skills
}

// 初始化默认修炼
func initDefaultCultivation() map[string]*GuildCultivation {
	cultivation := make(map[string]*GuildCultivation)

	// 初始化默认修炼数据
	cultivation["攻击修炼"] = &GuildCultivation{Current: 0, Limit: 25, Exp: 0}
	cultivation["防御修炼"] = &GuildCultivation{Current: 0, Limit: 25, Exp: 0}
	cultivation["法术修炼"] = &GuildCultivation{Current: 0, Limit: 25, Exp: 0}
	cultivation["法抗修炼"] = &GuildCultivation{Current: 0, Limit: 25, Exp: 0}

	return cultivation
}

// AddMember 添加成员
func (g *Guild) AddMember(member *GuildMember) bool {
	// 检查是否满员
	if g.MemberCount >= g.MemberLimit {
		return false
	}
	// 添加成员
	g.Members = append(g.Members, member)
	g.MemberCount++
	return true
}

// RemoveMember 删除成员
func (g *Guild) RemoveMember(id uint32) bool {
	for i, m := range g.Members {
		if m.ID == id {
			// 删除成员
			g.Members = append(g.Members[:i], g.Members[i+1:]...)
			g.MemberCount--
			return true
		}
	}
	return false
}

// FindMember 查找成员
func (g *Guild) FindMember(id uint32) *GuildMember {
	for _, m := range g.Members {
		if m.ID == id {
			return m
		}
	}
	return nil
}

// ChangeRole 更改职位
func (g *Guild) ChangeRole(id uint32, role GuildRole) bool {
	member := g.FindMember(id)
	if member == nil {
		return false
	}
	member.Role = role
	return true
}

// IsFull 是否满员
func (g *Guild) IsFull() bool {
	return g.MemberCount >= g.MemberLimit
}

// HasApplied 是否已申请
func (g *Guild) HasApplied(id uint32) bool {
	for _, m := range g.Applicants {
		if m.ID == id {
			return true
		}
	}
	return false
}

// GetBasicInfo 获取基础信息
func (g *Guild) GetBasicInfo() map[string]interface{} {
	return map[string]interface{}{
		"ID":   g.ID,
		"名称":   g.Name,
		"实力":   g.BattleWins, // 帮战胜利次数
		"帮派规模": g.Level,
		"现任帮主": g.Master,
		"副帮主":  g.Deputy,
		"宗旨":   g.Announce,
		"繁荣度":  g.Prosperity,
		"成员数量": g.MemberCount,
	}
}

// GetInfo 获取所有信息
func (g *Guild) GetInfo() map[string]interface{} {
	// 将所有非函数字段转为map
	return map[string]interface{}{
		"ID":          g.ID,
		"Name":        g.Name,
		"Announce":    g.Announce,
		"Level":       g.Level,
		"Founder":     g.Founder,
		"Master":      g.Master,
		"Deputy":      g.Deputy,
		"MemberLimit": g.MemberLimit,
		"MemberCount": g.MemberCount,
		"Prosperity":  g.Prosperity,
		"Fund":        g.Fund,
		"Material":    g.Material,
		"CreateTime":  g.CreateTime,
		"Members":     g.Members,
		"Applicants":  g.Applicants,
		"Buildings":   g.Buildings,
	}
}

// Initialize 初始化帮派数据
func (g *Guild) Initialize(data map[string]interface{}) {
	// 从map中获取数据并初始化帮派
	if name, ok := data["名称"].(string); ok {
		g.Name = name
	}
	if announce, ok := data["公告"].(string); ok {
		g.Announce = announce
	}
	if id, ok := data["ID"].(uint32); ok {
		g.ID = id
	}
	if level, ok := data["帮派规模"].(int32); ok {
		g.Level = level
	} else {
		g.Level = 1
	}
	if founder, ok := data["创始人"].(string); ok {
		g.Founder = founder
	}
	if master, ok := data["现任帮主"].(string); ok {
		g.Master = master
	} else if g.Founder != "" {
		g.Master = g.Founder
	}
	if deputy, ok := data["副帮主"].(string); ok {
		g.Deputy = deputy
	}
	if prosperity, ok := data["繁荣度"].(int32); ok {
		g.Prosperity = prosperity
	} else {
		g.Prosperity = 2000
	}
	if fund, ok := data["帮派资金"].(int64); ok {
		g.Fund = fund
	} else {
		g.Fund = 1000000
	}
	if material, ok := data["帮派资材"].(int32); ok {
		g.Material = material
	} else {
		g.Material = 6000
	}
	if createTime, ok := data["创建时间"].(int64); ok {
		g.CreateTime = createTime
	} else {
		g.CreateTime = time.Now().Unix()
	}
	if members, ok := data["成员数据"].([]*GuildMember); ok {
		g.Members = members
	} else {
		g.Members = make([]*GuildMember, 0)
	}
	if applicants, ok := data["申请人员"].([]*GuildMember); ok {
		g.Applicants = applicants
	} else {
		g.Applicants = make([]*GuildMember, 0)
	}
	if buildings, ok := data["帮派建筑"].(map[string]*GuildBuilding); ok {
		g.Buildings = buildings
	} else {
		g.Buildings = make(map[string]*GuildBuilding)
		// 初始化默认建筑
		g.Buildings["金库"] = &GuildBuilding{Count: 0, Exp: 0}
		g.Buildings["书院"] = &GuildBuilding{Count: 0, Exp: 0}
		g.Buildings["兽室"] = &GuildBuilding{Count: 0, Exp: 0}
		g.Buildings["厢房"] = &GuildBuilding{Count: 0, Exp: 0}
		g.Buildings["药房"] = &GuildBuilding{Count: 0, Exp: 0}
		g.Buildings["仓库"] = &GuildBuilding{Count: 0, Exp: 0}
	}

	// 初始化新增字段
	if battleWins, ok := data["帮战胜利"].(int32); ok {
		g.BattleWins = battleWins
	} else {
		g.BattleWins = 0
	}
	if research, ok := data["研究力"].(int32); ok {
		g.Research = research
	} else {
		g.Research = 500
	}
	if training, ok := data["训练力"].(int32); ok {
		g.Training = training
	} else {
		g.Training = 500
	}
	if action, ok := data["行动力"].(int32); ok {
		g.Action = action
	} else {
		g.Action = 500
	}
	if popularity, ok := data["人气度"].(int32); ok {
		g.Popularity = popularity
	} else {
		g.Popularity = 1000
	}
	if stability, ok := data["安定度"].(int32); ok {
		g.Stability = stability
	} else {
		g.Stability = 1000
	}
	if reserve, ok := data["储备金"].(int64); ok {
		g.Reserve = reserve
	} else {
		g.Reserve = 0
	}
	if maintainCost, ok := data["当前维护费"].(int32); ok {
		g.MaintainCost = maintainCost
	} else {
		g.MaintainCost = 1000
	}
	if maintainTime, ok := data["维护时间"].(string); ok {
		g.MaintainTime = maintainTime
	} else {
		g.MaintainTime = "整点"
	}
	if maintainStatus, ok := data["维护情况"].(string); ok {
		g.MaintainStatus = maintainStatus
	} else {
		g.MaintainStatus = "正常维护"
	}
	if skills, ok := data["技能数据"].(map[string]*GuildSkill); ok {
		g.Skills = skills
	} else {
		g.Skills = initDefaultSkills()
	}
	if cultivation, ok := data["修炼数据"].(map[string]*GuildCultivation); ok {
		g.Cultivation = cultivation
	} else {
		g.Cultivation = initDefaultCultivation()
	}

	// 计算成员数量
	g.MemberCount = int32(len(g.Members))
	// 设置成员上限
	if g.MemberLimit == 0 {
		g.MemberLimit = 30 // 默认成员上限
	}
}

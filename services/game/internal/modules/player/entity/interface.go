package entity

import (
	"gale/engine"
	"time"

	"server/services/game/internal/modules/player/entity/module"
	"server/services/game/internal/modules/player/model"

	"google.golang.org/protobuf/proto"
)

// Service 玩家服务接口
type Player interface {
	model.PlayerModel
	// 属性服务接口
	module.AttrModule
	// 经验服务接口
	module.ExperienceModule
	// 修炼服务接口
	module.CultivationModule
	// 货币服务接口
	module.CurrencyModule
	// 称谓服务接口
	module.DisplayModule
	// 技能服务接口
	module.SkillModule
	// 师门服务接口
	module.SchoolModule
	// 地图服务接口
	module.MapModule
	// 通知服务接口
	module.NotifyModule
	//称谓服务接口
	module.TitleModule
	// 获取连接
	GetConn() engine.Connection
	// 离线
	Offline()
	// 发送消息
	SendMsg(msgID uint32, msg proto.Message)
	// 强制离线
	ForceOffline(msg string)
	//登录游戏
	LoginGame() error
	// 获取创建时间
	GetCreateTime() time.Time
	// 获取最后发言时间
	GetLastChatTime() time.Time
	//设置最后发言时间
	SetLastChatTime(time.Time)
	//发送消息
	Send(msgID uint32, msg proto.Message)
	// 设置队伍ID
	SetTeamID(teamID uint32)
	// 设置摆摊ID
	SetStallID(stallID uint32)
	// 设置交易ID
	SetTradeID(tradeID uint32)
	// 设置战斗ID
	SetFightID(fightID uint32)
	// 获取队伍ID
	GetTeamID() uint32
	// 获取摆摊ID
	GetStallID() uint32
	// 获取交易ID
	GetTradeID() uint32
	// 获取战斗ID
	GetFightID() uint32
	// 是否在队伍中
	IsInTeam() bool
	// 是否在摆摊中
	IsInStall() bool
	// 是否在交易中
	IsInTrade() bool
	// 是否在战斗中
	IsInFight() bool
	// 是否购买了队伍队标
	IsBuyTeamLogo(logoID int32) bool
	// 帮派id
	GetGuildID() uint32
}

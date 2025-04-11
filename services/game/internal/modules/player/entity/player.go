package entity

import (
	"context"
	"gale/engine"
	"gale/log"
	"gale/utils/eventbus"
	"server/services/game/internal/common/cache"
	petModel "server/services/game/internal/modules/pet/model"
	"server/services/game/internal/modules/player/config"
	"server/services/game/internal/modules/player/entity/module"
	"server/services/game/internal/modules/player/model"
	"server/services/game/internal/pb"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"google.golang.org/protobuf/proto"
)

// PlayerEntity 实现 Entity 和 ViewerEntity 接口的玩家实体适配器
type PlayerEntity struct {
	*model.Player
	module.DisplayModule     // 直接嵌入称谓模块
	module.SkillModule       // 直接嵌入技能模块
	module.SchoolModule      // 直接嵌入师门模块
	module.CurrencyModule    // 直接嵌入货币模块
	module.AttrModule        // 直接嵌入属性模块
	module.CultivationModule // 直接嵌入修炼模块
	module.ExperienceModule  // 直接嵌入经验模块
	module.NotifyModule      // 直接嵌入通知模块
	module.MapModule         // 直接嵌入地图模块
	module.TitleModule       // 直接嵌入称号模块
	conn                     engine.Connection
	cache                    cache.Cache[uint32, *model.Player]
	config                   *config.Config
	eventbus                 eventbus.Bus
	LastChatTime             time.Time //最后发言的时间
	TeamID                   uint32    //队伍ID
	FightID                  uint32    //战斗ID
	StallID                  uint32    //摆摊ID
	TradeID                  uint32    //交易ID

}

// NewPlayerEntity 创建玩家实体
func NewPlayerEntity(player *model.Player, conn engine.Connection, config *config.Config, cache cache.Cache[uint32, *model.Player], eventbus eventbus.Bus) Player {

	// 参数验证
	if player == nil {
		log.Error("创建玩家实体失败: player 参数为空")
		return nil
	}

	p := &PlayerEntity{
		conn:     conn,
		Player:   player,
		config:   config,
		cache:    cache,
		eventbus: eventbus,
	}
	notify := module.NewNotifyModule(player, p.SendMsg, eventbus)
	p.NotifyModule = notify
	p.DisplayModule = module.NewDisplayModule(player, notify, p.update)
	p.SkillModule = module.NewSkillModule(player, notify, p.update)
	p.SchoolModule = module.NewSchoolModule(player, notify, p.update, config)
	p.CurrencyModule = module.NewCurrencyModule(player, notify, p.update)
	p.AttrModule = module.NewAttrModule(player, notify, p.update)
	p.CultivationModule = module.NewCultivationModule(player, notify, p.update)
	p.ExperienceModule = module.NewExperienceModule(player, notify, p.update, config)
	p.MapModule = module.NewMapModule(player, p.SendMsg, p.update, eventbus)
	p.TitleModule = module.NewTitleModule(player, notify, p.update)
	// 设置连接属性
	conn.SetPlayerID(player.ID)
	player.LoginAt = time.Now()
	return p
}

// 登录游戏
func (p *PlayerEntity) LoginGame() error {
	p.LoginAt = time.Now()
	p.Calculate()
	var pets []*petModel.Pet
	//发送宠物信息
	p.eventbus.Publish("pet.GetPetsend", p.ID, &pets)
	var petMsg []*pb.PetInfo
	if pets != nil {
		for _, pet := range pets {
			petMsg = append(petMsg, pet.ToProto()) 
		}
	}
	p.SendMsg(uint32(pb.MsgID_MSG_EnterGameResponse), &pb.EnterGameResponse{
		PlayerDisplayInfo: p.Player.ToDisplayProto(),
		MapInfo:           p.Player.Map.ToProto(),
		BaseInfo:          p.Player.BaseInfo.ToProto(),
		BattleAttr:        p.Player.ToAttrProto(),
		Pets:              petMsg,
	})
	//发送道具信息

	//发送任务信息
	return p.MapModule.EnterMap()

}

// 发送消息
func (p *PlayerEntity) SendMsg(msgID uint32, msg proto.Message) {

	if err := p.conn.SendProtoMsg(msgID, msg); err != nil {
		log.Errorf("发送消息失败: %v", err)
	}
}

// 获取连接
func (p *PlayerEntity) GetConn() engine.Connection {
	return p.conn
}

// 正常下线处理
func (p *PlayerEntity) Offline() {
	//TODO正常下线需要将副本地图等 还原
	p.MapModule.LeaveMap()
	p.LogoutAt = time.Now()
	p.OnlineTime = int64(time.Since(p.LoginAt).Seconds())
	p.conn.Close()
	if err := p.Save(); err != nil {
		log.Errorf("保存玩家数据失败: %v", err)
	}
}

// 强制下线
func (p *PlayerEntity) ForceOffline(msg string) {
	//发送下线消息
	//p.SendMsg(msgID uint32, msg proto.Message)
	//TODO 需要记录战斗 副本 队伍 一些状态需要继承过去
	p.Offline()
}

// 保存数据
func (p *PlayerEntity) Save() error {
	return p.cache.Set(context.Background(), p.ID, p.Player)
}

// 内部更新数据
func (p *PlayerEntity) update(update bson.M) {
	if err := p.cache.Update(context.Background(), p.ID, p.Player, cache.UpdateOption{
		Update: update,
	}); err != nil {
		log.Errorf("更新玩家数据失败: %v", err)
	}
}

// GetCreateTime 获取创建时间
func (p *PlayerEntity) GetCreateTime() time.Time {
	return p.CreateAt
}

// GetLastChatTime 获取最后发言时间
func (p *PlayerEntity) GetLastChatTime() time.Time {
	return p.LastChatTime
}

// 设置最后发言的时间
func (p *PlayerEntity) SetLastChatTime(time time.Time) {
	p.LastChatTime = time
}

// 设置队伍ID
func (p *PlayerEntity) SetTeamID(teamID uint32) {
	p.TeamID = teamID
}

// 发送消息
func (p *PlayerEntity) Send(msgID uint32, msg proto.Message) {
	if err := p.conn.SendProtoMsg(msgID, msg); err != nil {
		log.Errorf("玩家[%d]发送消息失败: %v", p.ID, err)
	}
}

// 是否在队伍中
func (p *PlayerEntity) IsInTeam() bool {
	return p.TeamID != 0
}

// 是否在摆摊中
func (p *PlayerEntity) IsInStall() bool {
	return p.StallID != 0
}

// 是否在战斗中
func (p *PlayerEntity) IsInFight() bool {
	return p.FightID != 0
}

// 是否在交易中
func (p *PlayerEntity) IsInTrade() bool {
	return p.TradeID != 0
}

// 获取队伍ID
func (p *PlayerEntity) GetTeamID() uint32 {
	return p.TeamID
}

// 获取摆摊ID
func (p *PlayerEntity) GetStallID() uint32 {
	return p.StallID
}

// 获取交易ID
func (p *PlayerEntity) GetTradeID() uint32 {
	return p.TradeID
}

// 获取战斗ID
func (p *PlayerEntity) GetFightID() uint32 {
	return p.FightID
}

// 设置摆摊ID
func (p *PlayerEntity) SetStallID(stallID uint32) {
	p.StallID = stallID
}

// 设置交易ID
func (p *PlayerEntity) SetTradeID(tradeID uint32) {
	p.TradeID = tradeID
}

// 设置战斗ID
func (p *PlayerEntity) SetFightID(fightID uint32) {
	p.FightID = fightID
}

// 是否购买了队伍队标
func (p *PlayerEntity) IsBuyTeamLogo(logoID int32) bool {
	return p.TeamLogoID[logoID]
}

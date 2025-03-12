package handler

import (
	"errors"
	"gale/engine"
	"gale/log"
	"server/services/game/internal/common/utils"
	"server/services/game/internal/modules/player/entity"
	"server/services/game/internal/modules/social/model"
	worldModel "server/services/game/internal/modules/world/model"
	"server/services/game/internal/pb"
	"time"

	"google.golang.org/protobuf/proto"
)

func (h *SocialHandler) SendChat(request engine.Request) {
	// 将请求中的数据反序列化为SendChatRequest结构体
	msg := &pb.SendChatRequest{}
	if err := proto.Unmarshal(request.GetData(), msg); err != nil {
		log.Errorf("反序列化发送聊天请求失败: %v", err)
		return
	}
	// 从请求中获取玩家数据
	playerdata, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	player := playerdata.(entity.Player)
	// 1. 检查发送条件
	if err := h.checkChatCondition(player, msg.Time); err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
	//2. 检查聊天内容
	if err := h.socialService.CheckContent(msg.Content); err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
	//3. 聊天内容过滤
	chatMessage := h.socialService.FilterContent(player.GetID(), player.GetName(), msg.Content, msg.Time, model.ChatType(msg.ChatType))
	// 6.	 根据聊天类型发送消息
	var err error
	switch msg.ChatType {
	case pb.ChatType_ChatTypeWorld:
		err = h.sendWorldChat(player, chatMessage)
	case pb.ChatType_ChatTypeTeam:
		err = h.sendTeamChat(player, chatMessage)
	case pb.ChatType_ChatTypeSchool:
		err = h.sendSchoolChat(player, chatMessage)
	case pb.ChatType_ChatTypeGuild:
		err = h.sendGuildChat(player, chatMessage)
	case pb.ChatType_ChatTypeRumor:
		err = h.sendRumorChat(player, chatMessage)
	case pb.ChatType_ChatTypeCurrent:
		err = h.sendCurrentChat(player, chatMessage)
	default:
		utils.SendError(request.GetConnection(), errors.New("无效的聊天类型"))
	}
	if err != nil {
		utils.SendError(request.GetConnection(), err)
	}
}

// 检查发送条件
func (h *SocialHandler) checkChatCondition(sender entity.Player, time int64) error {
	// 1. 检查等级
	if sender.GetLevel() < 10 {
		return errors.New("等级不足10级")
	}
	// 3. 检查是否禁言
	if sender.GetIsMuted() {
		return errors.New("你已经被禁言")
	}
	// 4. 角色建立后的半小时内不可使用此功能
	if sender.GetCreateTime().Unix()+30*60*1000 > time {
		return errors.New("角色建立后的半小时内不可使用此功能")
	}
	return nil
}

// 发送世界聊天
func (h *SocialHandler) sendWorldChat(sender entity.Player, chatMessage *model.ChatMessage) error {
	// 检查CD
	lastChatTime := sender.GetLastChatTime()
	if time.Since(lastChatTime) < 5*time.Second {
		return errors.New("5秒才可在世界频道发言一次")
	}
	sender.SetLastChatTime(time.Now())

	// 广播给所有在线玩家
	h.playerService.BroadcastOnlinePlayers(uint32(pb.MsgID_MSG_SendChatResponse), chatMessage.ToProto())
	return nil
}

// 发送队伍聊天
func (h *SocialHandler) sendTeamChat(sender entity.Player, chatMessage *model.ChatMessage) error {
	if !sender.IsInTeam() {
		return errors.New("你不在队伍中")
	}
	team, err := h.socialService.GetTeamInfo(sender)
	if err != nil {
		return err
	}
	h.playerService.BroadcastSpecifiedPlayers(team.GetMemberIDs(), uint32(pb.MsgID_MSG_SendChatResponse), chatMessage.ToProto())
	return nil
}

// 发送门派聊天
func (h *SocialHandler) sendSchoolChat(sender entity.Player, chatMessage *model.ChatMessage) error {
	if sender.GetSchoolID() == 0 {
		return errors.New("你目前没有门派")
	}
	h.playerService.BroadcastSchoolPlayers(sender.GetSchoolID(), uint32(pb.MsgID_MSG_SendChatResponse), chatMessage.ToProto())
	return nil
}

// 发送帮派聊天
func (h *SocialHandler) sendGuildChat(sender entity.Player, chatMessage *model.ChatMessage) error {
	if sender.GetGuildID() == 0 {
		return errors.New("你目前没有帮派")
	}
	var playerIDs []uint32
	//TODO获取对应帮派的IDs
	h.playerService.BroadcastSpecifiedPlayers(playerIDs, uint32(pb.MsgID_MSG_SendChatResponse), chatMessage.ToProto())
	return nil
}

// 发送传闻
func (h *SocialHandler) sendRumorChat(sender entity.Player, chatMessage *model.ChatMessage) error {
	//检查银子是否足够 需要2000
	// 传闻不显示发送者信息
	h.playerService.BroadcastOnlinePlayers(uint32(pb.ChatType_ChatTypeRumor), chatMessage.ToProto())
	return nil
}

// 发送当前聊天
func (h *SocialHandler) sendCurrentChat(sender entity.Player, chatMessage *model.ChatMessage) error {
	// 获取当前地图的玩家
	return h.worldService.NotifyArea(sender.GetMapID(), sender, func(entity worldModel.ViewerEntity) {
		h.playerService.SendProto(entity.GetID(), uint32(pb.MsgID_MSG_SendChatResponse), chatMessage.ToProto())
	})
}

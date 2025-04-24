package handler

import (
	"context"
	"errors"
	"gale/engine"
	"gale/log"
	"server/services/game/internal/common/utils"
	"server/services/game/internal/modules/player/entity"
	player "server/services/game/internal/modules/player/service"
	"server/services/game/internal/modules/social/service"

	World "server/services/game/internal/modules/world/service"
	"server/services/game/internal/pb"
)

type SocialHandler struct {
	socialService service.Service
	playerService player.Service
	worldService  World.Service
	ctx           context.Context
}

// 验证玩家id
func (h *SocialHandler) ValidatePlayerID(request engine.Request) {
	playerID, ok := request.GetConnection().GetPlayerID()
	if !ok {
		request.Abort()
		return
	}
	player, ok := h.playerService.GetPlayerEntity(playerID)
	if !ok {
		request.Abort()
		return
	}
	
	request.Set("player", player)
	request.RouterSlicesNext()
}
func NewSocialHandler(socialService service.Service, playerService player.Service, worldService World.Service) *SocialHandler {
	handler := &SocialHandler{
		socialService: socialService,
		playerService: playerService,
		worldService:  worldService,
	}

	return handler
}

// 队伍操作检查
func (h *SocialHandler) CheckTeam(request engine.Request) {
	playerData, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		request.Abort()
		return
	}
	player := playerData.(entity.Player)
	if !h.worldService.CheckTeam(player.GetMapID()) {
		utils.SendError(request.GetConnection(), errors.New("当前地图不能进行队伍操作"))
		request.Abort()
		return
	}
	// if err := utils.CanOperate(player.GetConn().GetPlayerStatus()); err != nil {
	// 	utils.SendError(request.GetConnection(), err)
	// 	request.Abort()
	// 	return
	// }
	request.RouterSlicesNext()
}

// 注册路由
func (h *SocialHandler) RegisterRouter(engine *engine.GaleEngine) {
	socialGroup := engine.Group(5000, 6000, h.ValidatePlayerID)
	{

		//队伍
		tempGroup := engine.Group(5000, 5100, h.CheckTeam)
		{
			tempGroup.AddHandler(uint32(pb.MsgID_MSG_TeamOperationRequest), h.TeamOperation)
			tempGroup.AddHandler(uint32(pb.MsgID_MSG_ChangeFormationRequest), h.ChangeFormation)
			tempGroup.AddHandler(uint32(pb.MsgID_MSG_SwapPositionRequest), h.SwapPosition)
			tempGroup.AddHandler(uint32(pb.MsgID_MSG_TransferLeaderRequest), h.TransferLeader)
			tempGroup.AddHandler(uint32(pb.MsgID_MSG_ApplyJoinTeamRequest), h.ApplyJoinTeam)
			tempGroup.AddHandler(uint32(pb.MsgID_MSG_SetLevelLimitRequest), h.SetLevelLimit)
			tempGroup.AddHandler(uint32(pb.MsgID_MSG_KickMemberRequest), h.KickMember)
			tempGroup.AddHandler(uint32(pb.MsgID_MSG_SetAutoAgreeRequest), h.SetAutoAgree)
			tempGroup.AddHandler(uint32(pb.MsgID_MSG_InvitePlayerRequest), h.InvitePlayer)
			tempGroup.AddHandler(uint32(pb.MsgID_MSG_RejectApplyRequest), h.RejectApply)
			tempGroup.AddHandler(uint32(pb.MsgID_MSG_AgreeApplyRequest), h.AgreeApply)
			tempGroup.AddHandler(uint32(pb.MsgID_MSG_ChangeTeamLogoRequest), h.ChangeTeamLogo)
		}
		//聊天
		socialGroup.AddHandler(uint32(pb.MsgID_MSG_SendChatRequest), h.SendChat)
		//帮派
		//好友

	}

}

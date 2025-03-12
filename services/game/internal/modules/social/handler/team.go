package handler

import (
	"errors"
	"gale/engine"
	"gale/log"
	"server/services/game/internal/common/utils"
	"server/services/game/internal/modules/player/entity"
	"server/services/game/internal/modules/social/model"

	"server/services/game/internal/pb"

	"google.golang.org/protobuf/proto"
)

// 队伍操作请求
func (h *SocialHandler) TeamOperation(request engine.Request) {
	msg := &pb.TeamOperationRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化队伍操作请求失败: %v", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	switch msg.Operation {
	case pb.TeamOperation_TeamOperationCreate:
		if err := h.socialService.CreateTeam(player.(entity.Player)); err != nil {
			utils.SendError(request.GetConnection(), err)
		}
	case pb.TeamOperation_TeamOperationLeave:

		if err := h.socialService.LeaveTeam(player.(entity.Player)); err != nil {
			utils.SendError(request.GetConnection(), err)
		}
	case pb.TeamOperation_TeamOperationClearApplyList:
		if err := h.socialService.ClearApplyList(player.(entity.Player)); err != nil {
			utils.SendError(request.GetConnection(), err)
		}
	}
}

// 改变阵法请求
func (h *SocialHandler) ChangeFormation(request engine.Request) {
	msg := &pb.ChangeFormationRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化改变阵法请求失败: %v", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	//改变阵法
	if err := h.socialService.ChangeFormation(player.(entity.Player), model.FormationInfo(msg.Formation)); err != nil {
		utils.SendError(request.GetConnection(), err)
	}

}

// 交换位置请求
func (h *SocialHandler) SwapPosition(request engine.Request) {
	msg := &pb.SwapPositionRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化交换位置请求失败: %v", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	if err := h.socialService.SwapPosition(player.(entity.Player), msg.TargetPlayerId, msg.TargetPlayerId2); err != nil {
		utils.SendError(request.GetConnection(), err)
	}
}

// 设置等级限制请求
func (h *SocialHandler) SetLevelLimit(request engine.Request) {
	msg := &pb.SetLevelLimitRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化设置等级限制请求失败: %v", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	if err := h.socialService.SetLevelLimit(player.(entity.Player), msg.MinLevel, msg.MaxLevel); err != nil {
		utils.SendError(request.GetConnection(), err)
	}
}

// 设置自动同意请求
func (h *SocialHandler) SetAutoAgree(request engine.Request) {
	msg := &pb.SetAutoAgreeRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化设置自动同意请求失败: %v", err)
		return
	}
	player, exists := request.Get("player")

	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	if err := h.socialService.SetAutoAgree(player.(entity.Player), msg.AutoAgree); err != nil {
		utils.SendError(request.GetConnection(), err)
	}
}

// 更换队标请求
func (h *SocialHandler) ChangeTeamLogo(request engine.Request) {
	msg := &pb.ChangeTeamLogoRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化更换队标请求失败: %v", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	if err := h.socialService.ChangeTeamLogo(player.(entity.Player), msg.LogoId); err != nil {
		utils.SendError(request.GetConnection(), err)
	}

}

// 踢出队员请求
func (h *SocialHandler) KickMember(request engine.Request) {
	msg := &pb.KickMemberRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化踢出队员请求失败: %v", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	if err := h.socialService.KickMember(player.(entity.Player), msg.TargetPlayerId); err != nil {
		utils.SendError(request.GetConnection(), err)
	}
}

// 转让队长请求
func (h *SocialHandler) TransferLeader(request engine.Request) {
	msg := &pb.TransferLeaderRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化转让队长请求失败: %v", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	if err := h.socialService.TransferLeader(player.(entity.Player), msg.TargetPlayerId); err != nil {
		utils.SendError(request.GetConnection(), err)
	}
}

// 申请加入队伍请求
func (h *SocialHandler) ApplyJoinTeam(request engine.Request) {
	msg := &pb.ApplyJoinTeamRequest{}
	err := proto.Unmarshal(request.GetData(), msg)

	if err != nil {
		log.Errorf("反序列化申请加入队伍请求失败: %v", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	if err := h.socialService.ApplyJoinTeam(player.(entity.Player), msg.TeamId); err != nil {
		utils.SendError(request.GetConnection(), err)
	}
}

// 邀请玩家请求
func (h *SocialHandler) InvitePlayer(request engine.Request) {
	msg := &pb.InvitePlayerRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化邀请玩家请求失败: %v", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	//判断邀请目标是否在队伍中
	playerEntity, exists := h.playerService.GetPlayerEntity(msg.TargetPlayerId)
	if !exists {
		utils.SendError(request.GetConnection(), errors.New("目标玩家不在线"))
		return
	}
	if playerEntity.IsInTeam() {
		utils.SendError(request.GetConnection(), errors.New("目标玩家已经在队伍中"))
		return
	}
	if err := h.socialService.InvitePlayer(player.(entity.Player), msg.TargetPlayerId); err != nil {
		utils.SendError(request.GetConnection(), err)
	}
}

// 拒绝申请请求
func (h *SocialHandler) RejectApply(request engine.Request) {
	msg := &pb.RejectApplyRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化拒绝申请请求失败: %v", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	if err := h.socialService.RejectApply(player.(entity.Player), msg.TargetPlayerId); err != nil {
		utils.SendError(request.GetConnection(), err)
	}
}

// 同意申请请求
func (h *SocialHandler) AgreeApply(request engine.Request) {
	msg := &pb.AgreeApplyRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化同意申请请求失败: %v", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家失败")
		return
	}
	if err := h.socialService.AgreeApply(player.(entity.Player), msg.TargetPlayerId); err != nil {
		utils.SendError(request.GetConnection(), err)
	}
}

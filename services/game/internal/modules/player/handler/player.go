package handler

import (
	"context"
	"server/services/game/internal/common/types"
	"server/services/game/internal/common/utils"
	"server/services/game/internal/modules/player/entity"
	player "server/services/game/internal/modules/player/service"
	social "server/services/game/internal/modules/social/service"
	"server/services/game/internal/pb"

	"gale/engine"
	"gale/log"

	"google.golang.org/protobuf/proto"
)

type PlayerHandler struct {
	playerService player.Service
	socialService social.Service
	ctx           context.Context
}

func NewPlayerHandler(playerService player.Service, socialService social.Service) *PlayerHandler {
	return &PlayerHandler{
		ctx: context.Background(),

		playerService: playerService,
		socialService: socialService,
	}
}

// 称谓操作
func (h *PlayerHandler) TitleOperation(request engine.Request) {
	msg := &pb.TitleOperationRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化称谓操作请求失败", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家数据失败")
		return

	}
	playerEntity := player.(*entity.PlayerEntity)
	switch msg.GetOperationType() {
	case pb.TitleOperationType_TITLE_OPERATION_TYPE_DELETE:
		err = playerEntity.DeleteTitle(msg.GetTitleId())
	case pb.TitleOperationType_TITLE_OPERATION_TYPE_SET:
		err = playerEntity.SetTitle(msg.GetTitleId())
	case pb.TitleOperationType_TITLE_OPERATION_TYPE_HIDE:
		err = playerEntity.HideTitle()
	case pb.TitleOperationType_TITLE_OPERATION_TYPE_CHANGE_EFFECT:
		err = playerEntity.ChangeTitleEffect(msg.GetTitleId())
	case pb.TitleOperationType_TITLE_OPERATION_TYPE_DELETE_EFFECT:
		err = playerEntity.DeleteTitleEffect(msg.GetTitleId())
	}
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
}

// 升级师门技能
func (h *PlayerHandler) UpgradeSchoolSkill(request engine.Request) {
	msg := &pb.UpgradeSchoolSkillRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化升级师门技能请求失败", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家数据失败")
		return
	}
	playerEntity := player.(*entity.PlayerEntity)
	err = playerEntity.UpgradeSchoolSkill(msg.GetSkillId())
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
}

// 升级生活技能
func (h *PlayerHandler) UpgradeLifeSkill(request engine.Request) {
	msg := &pb.UpgradeLifeSkillRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化升级生活技能请求失败", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家数据失败")
		return
	}
	playerEntity := player.(*entity.PlayerEntity)
	err = playerEntity.UpgradeLifeSkill(msg.GetSkillId())
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
}

// 设置快捷技能
func (h *PlayerHandler) SetShortcut(request engine.Request) {
	msg := &pb.SetShortcutRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化设置快捷技能请求失败", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家数据失败")
		return
	}
	playerEntity := player.(*entity.PlayerEntity)
	err = playerEntity.SetShortcut(msg.GetPosition(), msg.GetSkillId())
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
}

// 移除快捷技能
func (h *PlayerHandler) RemoveShortcut(request engine.Request) {
	msg := &pb.RemoveShortcutRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化移除快捷技能请求失败", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家数据失败")
		return
	}
	playerEntity := player.(*entity.PlayerEntity)
	err = playerEntity.RemoveShortcut(msg.GetPosition())
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
}

// 玩家移动
func (h *PlayerHandler) Move(request engine.Request) {
	msg := &pb.MoveRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化请求失败", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家数据失败")
		return
	}
	playerEntity := player.(*entity.PlayerEntity)
	if playerEntity.IsInTeam() {
		if temp, err := h.socialService.GetTeamInfo(playerEntity); err == nil {
			if !temp.IsLeader(playerEntity.GetID()) {
				return
			}
		}
	}
	if playerEntity.IsInStall() {
		return
	}
	if playerEntity.IsInFight() {
		return
	}
	if playerEntity.IsInTrade() {
		return
	}
	playerEntity.MoveTo(types.Point{X: msg.GetX(), Y: msg.GetY()})
}

// 更换动作
func (h *PlayerHandler) ChangeAction(request engine.Request) {
	msg := &pb.ChangeActionRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化请求失败", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家数据失败")
		return
	}
	playerEntity := player.(*entity.PlayerEntity)
	playerEntity.SetActionState(msg.ActionId)

}

// 更换方向
func (h *PlayerHandler) ChangeDirection(request engine.Request) {
	msg := &pb.ChangeDirRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化请求失败", err)
		return
	}
	player, exists := request.Get("player")
	if !exists {
		log.Errorf("获取玩家数据失败")
		return
	}
	playerEntity := player.(*entity.PlayerEntity)
	playerEntity.SetActionState(msg.Direction)

}
func (h *PlayerHandler) ExitGame(request engine.Request) {
	if playerId, ok :=request.GetConnection().GetPlayerID(); ok {
		h.playerService.PlayerLogout(h.ctx,playerId)
	}
}

// 验证玩家id
func (h *PlayerHandler) ValidatePlayerID(request engine.Request) {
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

// 注册路由
func (h *PlayerHandler) RegisterRouter(engine *engine.GaleEngine) {
	playerGroup := engine.Group(1000, 2000, h.ValidatePlayerID)
	{
		playerGroup.AddHandler(uint32(pb.MsgID_MSG_ExitGameRequest), h.ExitGame)
		playerGroup.AddHandler(uint32(pb.MsgID_MSG_MoveRequest), h.Move)
		playerGroup.AddHandler(uint32(pb.MsgID_MSG_TitleOperationRequest), h.TitleOperation)
		playerGroup.AddHandler(uint32(pb.MsgID_MSG_UpgradeSchoolSkillRequest), h.UpgradeSchoolSkill)
		playerGroup.AddHandler(uint32(pb.MsgID_MSG_UpgradeLifeSkillRequest), h.UpgradeLifeSkill)
		playerGroup.AddHandler(uint32(pb.MsgID_MSG_SetShortcutRequest), h.SetShortcut)
		playerGroup.AddHandler(uint32(pb.MsgID_MSG_RemoveShortcutRequest), h.RemoveShortcut)
		playerGroup.AddHandler(uint32(pb.MsgID_MSG_ChangeActionRequest), h.ChangeAction)
		playerGroup.AddHandler(uint32(pb.MsgID_MSG_ChangeDirRequest), h.ChangeDirection)

	}
}

package handler

import (
	"context"
	"errors"
	"gale/engine"
	"gale/log"
	"server/services/game/internal/common/datatable/table"
	"server/services/game/internal/common/types"
	"server/services/game/internal/common/utils"
	"server/services/game/internal/modules/player/entity"
	player "server/services/game/internal/modules/player/service"
	worldService "server/services/game/internal/modules/world/service"
	"server/services/game/internal/pb"

	"google.golang.org/protobuf/proto"
)

type WorldHandler struct {
	worldService  worldService.Service
	playerService player.Service
	ctx           context.Context
}

func NewWorldHandler(worldService worldService.Service, playerService player.Service) *WorldHandler {
	return &WorldHandler{
		worldService:  worldService,
		playerService: playerService,
		ctx:           context.Background(),
	}
}

// 验证玩家id
func (h *WorldHandler) ValidatePlayerID(request engine.Request) {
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

// 更新位置
func (h *WorldHandler) UpdatePosition(request engine.Request) {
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
	h.worldService.UpdateEntityPosition(playerEntity.Map.MapID, playerEntity.ID, types.Point{X: msg.GetX(), Y: msg.GetY()})
}

// 停止移动
func (h *WorldHandler) StopMoveRequest(request engine.Request) {
	msg := &pb.StopMoveRequest{}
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
	playerEntity.SetDirection(msg.Direction)
	playerEntity.SetActionState(0)
	h.worldService.UpdateEntityPosition(playerEntity.Map.MapID, playerEntity.ID, types.Point{X: msg.GetX(), Y: msg.GetY()})
}

// 停止移动
func (h *WorldHandler) EnterTransporter(request engine.Request) {
	msg := &pb.EnterTransporterRequest{}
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
	if err = h.worldService.Transport(playerEntity.ID, playerEntity.Map.MapID, msg.GetTransporterId()); err != nil {
		log.Errorf("传送失败", err)
	}
	utils.SendMsg(request.GetConnection(), uint32(pb.MsgID_MSG_ChangeMapResponse), &pb.ChangeMapResponse{
		MapInfo: &pb.MapInfo{
			MapId: playerEntity.Map.MapID,
			X:     playerEntity.Map.PosX,
			Y:     playerEntity.Map.PosY,
		},
	})
}

// 获取NPC对话
func (h *WorldHandler) NpcDialogue(request engine.Request) {
	msg := &pb.NpcDialogueRequest{}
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
	npc := table.Npc.GetByID(int32(msg.GetNpcId()))
	if playerEntity.GetPosition().Distance(types.Point{X: npc.PosX, Y: npc.PosY}) > 600 {
		utils.SendError(request.GetConnection(), errors.New("距离NPC太远"))
		return
	}
	utils.SendMsg(request.GetConnection(), uint32(pb.MsgID_MSG_NpcDialogueResponse), &pb.NpcDialogueResponse{
		NpcId:  msg.GetNpcId(),
	})

}
func (h *WorldHandler) RegisterRouter(engine *engine.GaleEngine) {
	worldGroup := engine.Group(4000, 5000, h.ValidatePlayerID)
	{
		worldGroup.AddHandler(uint32(pb.MsgID_MSG_UpdatePositionRequest), h.UpdatePosition)
		worldGroup.AddHandler(uint32(pb.MsgID_MSG_StopMoveRequest), h.StopMoveRequest)
		worldGroup.AddHandler(uint32(pb.MsgID_MSG_EnterTransporterRequest), h.EnterTransporter)
		worldGroup.AddHandler(uint32(pb.MsgID_MSG_NpcDialogueRequest), h.NpcDialogue)
	}
}

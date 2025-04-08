package handler

import (
	"context"
	"gale/engine"
	"gale/log"
	"server/services/game/internal/common/types"
	"server/services/game/internal/modules/player/entity"
	player "server/services/game/internal/modules/player/service"
	worldService "server/services/game/internal/modules/world/service"
	"server/services/game/internal/pb"

	"github.com/golang/protobuf/proto"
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

func (h *WorldHandler) RegisterRouter(engine *engine.GaleEngine) {
	worldGroup := engine.Group(4000, 5000, h.ValidatePlayerID)
	{
		worldGroup.AddHandler(uint32(pb.MsgID_MSG_UpdatePositionRequest), h.UpdatePosition)
		worldGroup.AddHandler(uint32(pb.MsgID_MSG_StopMoveRequest), h.StopMoveRequest)
	}
}

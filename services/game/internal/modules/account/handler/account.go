package handler

import (
	"context"
	"server/services/game/internal/common/utils"
	account "server/services/game/internal/modules/account/service"
	item "server/services/game/internal/modules/item/service"
	pet "server/services/game/internal/modules/pet/service"
	player "server/services/game/internal/modules/player/service"
	"server/services/game/internal/pb"

	"gale/engine"
	"gale/log"

	"google.golang.org/protobuf/proto"
)

type AccountHandler struct {
	accountService account.Service
	playerService  player.Service
	itemService    item.Service
	petService     pet.Service
	version        *string
}

func NewAccountHandler(accountService account.Service, playerService player.Service, itemService item.Service, petService pet.Service, version *string) *AccountHandler {
	return &AccountHandler{
		accountService: accountService,
		version:        version,
		playerService:  playerService,
		itemService:    itemService,
		petService:     petService,
	}
}

func (h *AccountHandler) CreatePlayer(request engine.Request) {
	msg := &pb.CreatePlayerRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化创建玩家请求失败", err)
		return
	}
	ctx := context.Background()
	player, err := h.playerService.CreatePlayer(ctx, msg.GetAccountId(), msg.GetName(), msg.GetModelId())
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
	if err := h.itemService.CreateBag(ctx, player.ID); err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
	//添加守护兽
	if err := h.petService.CreatePet(ctx, player.ID); err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}

	if err := h.accountService.AddPlayer(ctx, msg.GetAccountId(), player.ID); err != nil {
		utils.SendError(request.GetConnection(), err)
		h.playerService.DeletePlayer(ctx, player.ID)
		h.itemService.DeleteBag(ctx, player.ID)
		h.petService.DeletePet(ctx, player.ID)
		return
	}

	utils.SendMsg(request.GetConnection(), uint32(pb.MsgID_MSG_CreatePlayerResponse), &pb.CreatePlayerResponse{
		Player: player.ToPlayerDisplayInfo(),
	})
}

func (h *AccountHandler) SelectPlayer(request engine.Request) {
	msg := &pb.SelectPlayerRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化选择玩家请求失败", err)
		return
	}
	ctx := context.Background()
	players, err := h.accountService.GetPlayersByAccountID(ctx, msg.AccountId)
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
	err = h.playerService.PlayerLogin(ctx, players[msg.PlayerIndex], request.GetConnection())
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
}

// 登录
func (h *AccountHandler) AccountLogin(request engine.Request) {
	msg := &pb.LoginRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化登录请求失败", err)
	}
	ctx := context.Background()
	account, err := h.accountService.Login(ctx, msg.GetAccount(), msg.GetPassword(), msg.GetDevice(), msg.GetPlatform(), msg.GetDeviceId(), msg.GetVersion())
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}

	players := make([]*pb.PlayerDisplayInfo, 0)

	for _, playerID := range account.Players {
		player, err := h.playerService.GetPlayer(ctx, playerID)
		if err != nil {
			log.Errorf("获取玩家失败", err)
		}

		players = append(players, player.ToPlayerDisplayInfo())
	}
	utils.SendMsg(request.GetConnection(), uint32(pb.MsgID_MSG_LoginResponse), &pb.LoginResponse{
		Players: players,
	})

}

// 注册
func (h *AccountHandler) Register(request engine.Request) {
	msg := &pb.RegisterRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化注册请求失败", err)
		return
	}
	ctx := context.Background()
	err = h.accountService.Register(ctx, msg.GetUsername(), msg.GetPassword(), msg.GetSecurityCode())
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
	utils.SendMsg(request.GetConnection(), uint32(pb.MsgID_MSG_RegisterResponse), &pb.RegisterResponse{
		Result: "注册成功",
	})
}

func (h *AccountHandler) RegisterRouter(engine *engine.GaleEngine) {
	engine.AddRouterSlices(uint32(pb.MsgID_MSG_LoginRequest), h.AccountLogin)
	engine.AddRouterSlices(uint32(pb.MsgID_MSG_RegisterRequest), h.Register)
	engine.AddRouterSlices(uint32(pb.MsgID_MSG_CreatePlayerRequest), h.CreatePlayer)
	engine.AddRouterSlices(uint32(pb.MsgID_MSG_SelectPlayerRequest), h.SelectPlayer)

}

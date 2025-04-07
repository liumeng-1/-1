package handler

import (
	"context"
	"errors"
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
	ctx            context.Context
}

func NewAccountHandler(accountService account.Service, playerService player.Service, itemService item.Service, petService pet.Service, version *string) *AccountHandler {
	return &AccountHandler{
		accountService: accountService,
		version:        version,
		playerService:  playerService,
		itemService:    itemService,
		petService:     petService,
		ctx:            context.Background(),
	}
}

func (h *AccountHandler) CreatePlayer(request engine.Request) {
	msg := &pb.CreatePlayerRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化创建玩家请求失败", err)
		return
	}
	accountId, ok := request.GetConnection().GetProperty("accountID")
	if !ok {
		utils.SendError(request.GetConnection(), errors.New("获取账号ID失败"))
		return
	}
	player, err := h.playerService.CreatePlayer(h.ctx, accountId.(uint32), msg.GetName(), msg.GetModelId())
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
	if err := h.itemService.CreateBag(h.ctx, player.ID); err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
	//添加守护兽
	if err := h.petService.CreatePet(h.ctx, player.ID); err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}

	if err := h.accountService.AddPlayer(h.ctx, accountId.(uint32), player.ID); err != nil {
		utils.SendError(request.GetConnection(), err)
		h.playerService.DeletePlayer(h.ctx, player.ID)
		h.itemService.DeleteBag(h.ctx, player.ID)
		h.petService.DeletePet(h.ctx, player.ID)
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
	accountId, ok := request.GetConnection().GetProperty("accountID")
	if !ok {
		utils.SendError(request.GetConnection(), errors.New("获取账号ID失败"))
		return
	}
	
	players, err := h.accountService.GetPlayersByAccountID(h.ctx, accountId.(uint32))
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
	
	if msg.PlayerIndex> int32(len(players))  {
		utils.SendError(request.GetConnection(), errors.New("玩家不存在"))
		return
	}
	err = h.playerService.PlayerLogin(h.ctx, players[msg.PlayerIndex], request.GetConnection())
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

	account, err := h.accountService.Login(h.ctx, msg.GetAccount(), msg.GetPassword(), msg.GetDevice(), msg.GetPlatform(), msg.GetDeviceId(), msg.GetVersion())
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}

	players := make([]*pb.PlayerDisplayInfo, 0)

	for _, playerID := range account.Players {
		player, err := h.playerService.GetPlayer(h.ctx, playerID)
		if err != nil {
			log.Errorf("获取玩家失败", err)
		}

		players = append(players, player.ToPlayerDisplayInfo())
	}
	request.GetConnection().SetProperty("accountID", account.ID)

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

	err = h.accountService.Register(h.ctx, msg.GetUsername(), msg.GetPassword(), msg.GetSecurityCode())
	if err == nil {
		err = errors.New("注册成功")
	}
	utils.SendMsg(request.GetConnection(), uint32(pb.MsgID_MSG_RegisterResponse), &pb.RegisterResponse{
		Result: err.Error(),
	})
}

func (h *AccountHandler) RegisterRouter(engine *engine.GaleEngine) {
	engine.AddRouterSlices(uint32(pb.MsgID_MSG_LoginRequest), h.AccountLogin)
	engine.AddRouterSlices(uint32(pb.MsgID_MSG_RegisterRequest), h.Register)
	engine.AddRouterSlices(uint32(pb.MsgID_MSG_CreatePlayerRequest), h.CreatePlayer)
	engine.AddRouterSlices(uint32(pb.MsgID_MSG_SelectPlayerRequest), h.SelectPlayer)

}

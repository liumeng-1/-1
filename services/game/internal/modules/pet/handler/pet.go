package handler

import (
	"context"
	"fmt"
	"gale/engine"
	"gale/log"
	"server/services/game/internal/common/utils"

	"server/services/game/internal/modules/pet/model"
	pet "server/services/game/internal/modules/pet/service"
	player "server/services/game/internal/modules/player/service"
	"server/services/game/internal/pb"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

type PetHandler struct {
	petService    pet.Service
	playerService player.Service
	ctx           context.Context
}

func NewPetHandler(petService pet.Service, playerService player.Service) *PetHandler {
	return &PetHandler{
		petService:    petService,
		playerService: playerService,
		ctx:           context.Background(),
	}
}

// 验证id和宠物数据
func (h *PetHandler) ValidatePetID(request engine.Request) {
	// 获取玩家ID
	playerID, ok := request.GetConnection().GetPlayerID()
	if !ok {
		utils.SendError(request.GetConnection(), fmt.Errorf("玩家不存在"))
		request.Abort()
		return
	}

	// 使用动态消息解析
	rawMsg := &dynamicpb.Message{}
	err := proto.Unmarshal(request.GetData(), rawMsg)
	if err != nil {
		log.Errorf("反序列化验证宠物ID请求失败", err)
		request.Abort()
		return
	}

	// 反射获取 pet_id 字段
	fd := rawMsg.Descriptor().Fields().ByName("pet_id")
	if fd == nil || fd.Kind() != protoreflect.Uint32Kind {
		log.Errorf("验证宠物ID请求失败,宠物ID字段类型错误")
		request.Abort()
		return
	}

	// 获取 uint32 值
	petID := uint32(rawMsg.Get(fd).Uint())

	// 验证宠物所有权
	petData, err := h.petService.GetPet(h.ctx, petID)
	if err != nil || petData.OwnerID != playerID {
		utils.SendError(request.GetConnection(), fmt.Errorf("宠物不存在"))
		request.Abort()
		return
	}
	// if err := utils.CanOperate(request.GetConnection().GetPlayerStatus()); err != nil {
	// 	utils.SendError(request.GetConnection(), err)
	// 	request.Abort()
	// 	return
	// }
	// 存储到上下文
	request.Set("pet_data", petData)
	request.RouterSlicesNext()
}

// 获取守护兽
func (h *PetHandler) GetGuardianPet(request engine.Request) {

	// 获取玩家ID
	playerID, ok := request.GetConnection().GetPlayerID()
	if !ok {
		utils.SendError(request.GetConnection(), fmt.Errorf("玩家不存在"))
		return
	}
	if guardian, err := h.petService.GetGuardian(h.ctx, playerID); err == nil {
		utils.SendMsg(request.GetConnection(), uint32(pb.MsgID_MSG_GuardianResponse),
			&pb.GuardianResponse{Guardian: guardian.ToProto()})
	}
}

// 守护兽改名
func (h *PetHandler) ChangeGuardianName(request engine.Request) {

	// 获取玩家ID
	playerID, ok := request.GetConnection().GetPlayerID()
	if !ok {
		utils.SendError(request.GetConnection(), fmt.Errorf("玩家不存在"))
		return
	}
	msg := &pb.ChangeGuardianNameRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化重命名请求失败", err)
		return
	}
	if guardian, err := h.petService.ChangeGuardianName(h.ctx, playerID, msg.GetName()); err == nil {
		utils.SendMsg(request.GetConnection(), uint32(pb.MsgID_MSG_GuardianResponse),
			&pb.GuardianResponse{Guardian: guardian.ToProto()})
		utils.SendTip(request.GetConnection(), "宠物改名成功")
	} else {
		utils.SendError(request.GetConnection(), err)
	}
}

// 守护兽观看
func (h *PetHandler) SetGuardianWatch(request engine.Request) {

	// 获取玩家ID
	playerID, ok := request.GetConnection().GetPlayerID()
	if !ok {
		utils.SendError(request.GetConnection(), fmt.Errorf("玩家不存在"))
		return
	}
	msg := &pb.ChangeGuardianNameRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化重命名请求失败", err)
		return
	}
	if guardian, err := h.petService.SetGuardianWatch(h.ctx, playerID); err == nil {
		utils.SendMsg(request.GetConnection(), uint32(pb.MsgID_MSG_GuardianResponse),
			&pb.GuardianResponse{Guardian: guardian.ToProto()})
		if guardian.IsWatching {
			utils.SendTip(request.GetConnection(), "宠物开始观看")
		}
		if !guardian.IsWatching {
			utils.SendTip(request.GetConnection(), "宠物停止观看")
		}
	} else {
		utils.SendError(request.GetConnection(), err)
	}
}

// 重命名
func (h *PetHandler) Rename(request engine.Request) {
	petData, exists := request.Get("pet_data")
	if !exists {
		return
	}
	msg := &pb.PetRenameRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化重命名请求失败", err)
		return
	}
	if err := h.petService.Rename(h.ctx, petData.(*model.Pet), msg.NewName); err != nil {
		utils.SendError(request.GetConnection(), err)
	}
	utils.SendTip(request.GetConnection(), "召唤兽改名成功")

}

// 改变染色
func (h *PetHandler) ChangeDye(request engine.Request) {
	petData, exists := request.Get("pet_data")
	if !exists {
		return
	}
	msg := &pb.PetChangeDyeRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化改变染色请求失败", err)
		return
	}
	if err := h.petService.ChangeDye(h.ctx, petData.(*model.Pet), msg.DyeId); err != nil {
		utils.SendError(request.GetConnection(), err)
	}

}

// 穿戴装备
func (h *PetHandler) WearEquip(request engine.Request) {
	petData, exists := request.Get("pet_data")
	if !exists {
		return
	}
	msg := &pb.PetWearEquipRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化穿戴装备请求失败", err)
		return
	}
	if err := h.petService.WearEquip(h.ctx, petData.(*model.Pet), msg.Slot, msg.ItemId); err != nil {
		utils.SendError(request.GetConnection(), err)
	}

}

// 移除装备
func (h *PetHandler) RemoveEquip(request engine.Request) {
	petData, exists := request.Get("pet_data")
	if !exists {
		return
	}
	msg := &pb.PetRemoveEquipRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化移除装备请求失败", err)
		return
	}
	if err := h.petService.RemoveEquip(h.ctx, petData.(*model.Pet), msg.Slot); err != nil {
		utils.SendError(request.GetConnection(), err)
	}

}

// 训练
func (h *PetHandler) Train(request engine.Request) {
	petData, exists := request.Get("pet_data")
	if !exists {
		return
	}
	msg := &pb.PetTrainRequest{}
	err := proto.Unmarshal(request.GetData(), msg)
	if err != nil {
		log.Errorf("反序列化训练请求失败", err)
		return
	}

	if err := h.petService.Train(h.ctx, petData.(*model.Pet)); err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}

}

// 设置出战
func (h *PetHandler) SetFightingPet(request engine.Request) {
	petData, exists := request.Get("pet_data")
	if !exists {
		return
	}
	if err := h.petService.SetFightingPet(h.ctx, petData.(*model.Pet)); err != nil {
		utils.SendError(request.GetConnection(), err)
	}
	if petData.(*model.Pet).IsFighting {
		utils.SendTip(request.GetConnection(), "设置出战成功")
	} else {
		utils.SendTip(request.GetConnection(), "取消出战成功")
	}
	utils.SendMsg(request.GetConnection(), uint32(pb.MsgID_MSG_PetSetFightingRequest), &pb.SetFightingPetResponse{
		PetId: petData.(*model.Pet).ID,
	})
}

// 设置观战
func (h *PetHandler) SetWatchingPet(request engine.Request) {
	petData, exists := request.Get("pet_data")
	if !exists {
		return
	}
	playerID, ok := request.GetConnection().GetPlayerID()
	if !ok {
		request.Abort()
		return
	}
	_, err := h.playerService.GetPlayer(h.ctx, playerID)
	if err != nil {
		utils.SendError(request.GetConnection(), err)
		return
	}
	// if petData.(*model.Pet).Level > player.Level+10 {
	// 	utils.SendError(request.GetConnection(), fmt.Errorf("宠物等级过高"))
	// 	return
	// }
	if err := h.petService.SetWatchingPet(h.ctx, petData.(*model.Pet)); err != nil {
		utils.SendError(request.GetConnection(), err)
	}
	if petData.(*model.Pet).IsWatching {
		utils.SendTip(request.GetConnection(), "设置观看成功")
	} else {
		utils.SendTip(request.GetConnection(), "取消观看成功")
	}
	//TODO 地图发送信息
	utils.SendMsg(request.GetConnection(), uint32(pb.MsgID_MSG_PetSetWatchingResponse), &pb.SetWatchingPetResponse{
		PetId: petData.(*model.Pet).ID,
	})

}

// RegisterRouter 注册路由
func (h *PetHandler) RegisterRouter(engine *engine.GaleEngine) {

	engine.AddRouterSlices(uint32(pb.MsgID_MSG_GetGuardianPetRequest), h.GetGuardianPet)
	engine.AddRouterSlices(uint32(pb.MsgID_MSG_ChangeGuardianNameRequest), h.ChangeGuardianName)
	engine.AddRouterSlices(uint32(pb.MsgID_MSG_SetGuardianWatchRequest), h.SetGuardianWatch)

	petsGroup := engine.Group(3100, 4000, h.ValidatePetID)
	{
		//设置出战
		petsGroup.AddHandler(uint32(pb.MsgID_MSG_PetSetFightingRequest), h.SetFightingPet)
		//设置观战
		petsGroup.AddHandler(uint32(pb.MsgID_MSG_PetSetWatchingRequest), h.SetWatchingPet)
		//重命名
		petsGroup.AddHandler(uint32(pb.MsgID_MSG_PetRenameRequest), h.Rename)
		//改变染色
		petsGroup.AddHandler(uint32(pb.MsgID_MSG_PetChangeDyeRequest), h.ChangeDye)
		//穿戴装备
		petsGroup.AddHandler(uint32(pb.MsgID_MSG_PetWearEquipRequest), h.WearEquip)
		//移除装备
		petsGroup.AddHandler(uint32(pb.MsgID_MSG_PetRemoveEquipRequest), h.RemoveEquip)
		//训练
		petsGroup.AddHandler(uint32(pb.MsgID_MSG_PetTrainRequest), h.Train)
	}
}

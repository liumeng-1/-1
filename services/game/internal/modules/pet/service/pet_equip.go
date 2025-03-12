package service

import (
	"context"
	"fmt"
	"server/services/game/internal/common/cache"
	"server/services/game/internal/common/datatable/table"

	"server/services/game/internal/modules/pet/model"
)

var _ PetEquipService = (*petEquipService)(nil)

type PetEquipService interface {
	// 穿戴装备
	WearEquip(ctx context.Context, pet *model.Pet, slot int32, itemID int32) error
	// 脱下装备
	RemoveEquip(ctx context.Context, pet *model.Pet, slot int32) error
	// 添加饰品
	AddOrnament(ctx context.Context, pet *model.Pet) error
	// 脱下饰品
	RemoveOrnament(ctx context.Context, pet *model.Pet) error
}

type petEquipService struct {
	cache cache.Cache[uint32, *model.Pet]
}

func NewPetEquipService(cache cache.Cache[uint32, *model.Pet]) *petEquipService {
	return &petEquipService{cache: cache}
}

// WearEquip 穿戴装备
func (s *petEquipService) WearEquip(ctx context.Context, pet *model.Pet, slot int32, itemID int32) error {

	// 验证装备槽位
	if slot <= 0 {
		return fmt.Errorf("装备槽位为空")
	}

	// 验证装备是否存在
	if table.Item.GetByID(itemID) == nil {
		return fmt.Errorf("装备不存在")
	}

	// 验证装备是否已存在
	if _, exists := pet.Equips[slot]; exists {
		return fmt.Errorf("装备已存在")
	}
	pet.Equips[slot] = itemID
	pet.RefreshAttrs()
	// 保存更新
	return s.cache.Set(ctx, pet.ID, pet)
}

// RemoveEquip 脱下装备
func (s *petEquipService) RemoveEquip(ctx context.Context, pet *model.Pet, slot int32) error {

	// 验证装备槽位
	if slot <= 0 {
		return fmt.Errorf("装备槽位为空")
	}

	// 验证装备是否存在
	if _, exists := pet.Equips[slot]; !exists {
		return fmt.Errorf("装备槽位为空")
	}
	delete(pet.Equips, slot)
	pet.RefreshAttrs()
	// 保存更新
	return s.cache.Set(ctx, pet.ID, pet)
}

// AddOrnament 添加饰品
func (s *petEquipService) AddOrnament(ctx context.Context, pet *model.Pet) error {

	if pet.HasOrnamentOn {
		return fmt.Errorf("该召唤兽已佩戴饰品")
	}
	pet.HasOrnamentOn = true
	pet.RefreshAttrs()
	// 保存更新
	return s.cache.Set(ctx, pet.ID, pet)
}

// RemoveOrnament 脱下饰品
func (s *petEquipService) RemoveOrnament(ctx context.Context, pet *model.Pet) error {

	if !pet.HasOrnamentOn {
		return fmt.Errorf("该召唤兽未佩戴饰品")
	}
	pet.HasOrnamentOn = false
	pet.RefreshAttrs()
	// 保存更新
	return s.cache.Set(ctx, pet.ID, pet)
}

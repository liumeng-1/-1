package service

import (
	"context"
	"server/services/game/internal/common/cache"
	"server/services/game/internal/modules/item/model"
	
)

var _ EquipmentService = (*equipmentService)(nil)

type EquipmentService interface {
	//获取武器模型id 0代表没有武器
	GetWeaponModelID(ctx context.Context, bag *model.Bag) int32
	//获取时装信息模型ID
	GetFashionInfoModelID(ctx context.Context, bag *model.Bag) (int32, int32, int32, int32)
}

type equipmentService struct {
	bagCache  cache.Cache[uint32, *model.Bag]
	itemCache cache.Cache[uint32, *model.Item]
}

func NewEquipmentService(bagCache cache.Cache[uint32, *model.Bag], itemCache cache.Cache[uint32, *model.Item]) *equipmentService {
	return &equipmentService{
		bagCache:  bagCache,
		itemCache: itemCache,
	}
}

// 获取武器模型id 0代表没有武器
func (s *equipmentService) GetWeaponModelID(ctx context.Context, bag *model.Bag) int32 {
	if bag.Equipment[model.EquipmentWeapon] == 0 {
		return 0
	}
	weapon, err := s.itemCache.Get(ctx, bag.Equipment[model.EquipmentWeapon])
	if err != nil {
		return 0
	}
	return weapon.ConfigID
}

// 获取时装信息模型ID
func (s *equipmentService) GetFashionInfoModelID(ctx context.Context, bag *model.Bag) (clothesID int32, weaponID int32, auraID int32, trailID int32) {
	fashionClothes := bag.Equipment[model.FashionClothes]
	fashionWeapon := bag.Equipment[model.FashionWeapon]
	fashionAura := bag.Equipment[model.FashionAura]
	fashionTrail := bag.Equipment[model.FashionTrail]

	if fashionClothes != 0 {
		if clothes, err := s.itemCache.Get(ctx, fashionClothes); err == nil {
			clothesID = clothes.ConfigID
		}
	}

	if fashionWeapon != 0 {
		if weapon, err := s.itemCache.Get(ctx, fashionWeapon); err == nil {
			weaponID = weapon.ConfigID
		}
	}

	if fashionAura != 0 {
		if aura, err := s.itemCache.Get(ctx, fashionAura); err == nil {
			auraID = aura.ConfigID
		}
	}

	if fashionTrail != 0 {
		if trail, err := s.itemCache.Get(ctx, fashionTrail); err == nil {
			trailID = trail.ConfigID
		}
	}
	return
}

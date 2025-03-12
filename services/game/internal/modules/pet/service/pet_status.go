package service

import (
	"context"
	"server/services/game/internal/common/cache"
	"server/services/game/internal/modules/pet/model"

	"go.mongodb.org/mongo-driver/bson"
)

var _ PetStatusService = (*petStatusService)(nil)

type PetStatusService interface {

	//获取玩家当前观战的召唤兽
	GetWatchingPet(ctx context.Context, playerID uint32) (*model.Pet, error)
	//获取玩家当前参战的召唤兽
	GetFightingPet(ctx context.Context, playerID uint32) (*model.Pet, error)
	//设置观战召唤兽
	SetWatchingPet(ctx context.Context, pet *model.Pet) error
	//设置参战召唤兽
	SetFightingPet(ctx context.Context, pet *model.Pet) error
}

type petStatusService struct {
	cache cache.Cache[uint32, *model.Pet]
}

func NewPetStatusService(cache cache.Cache[uint32, *model.Pet]) *petStatusService {
	return &petStatusService{cache: cache}
}

// 获取玩家当前观战的召唤兽
func (s *petStatusService) GetWatchingPet(ctx context.Context, playerID uint32) (*model.Pet, error) {
	return s.cache.FindOne(ctx, bson.M{
		"owner_id":    playerID,
		"is_watching": true,
		"in_storage":  false,
	})
}

// 获取玩家当前参战的召唤兽
func (s *petStatusService) GetFightingPet(ctx context.Context, playerID uint32) (*model.Pet, error) {
	return s.cache.FindOne(ctx, bson.M{
		"owner_id":    playerID,
		"is_fighting": true,
		"in_storage":  false,
	})
}

// 设置观战召唤兽
func (s *petStatusService) SetWatchingPet(ctx context.Context, pet *model.Pet) error {

	// 1. 先取消当前正在观战的召唤兽
	if currentWatching, err := s.GetWatchingPet(ctx, pet.OwnerID); err == nil && currentWatching != nil {
		if currentWatching.ID != pet.ID { // 如果不是同一只召唤兽才需要取消
			_ = s.cancelWatching(ctx, currentWatching)
		} else {
			return s.cancelFighting(ctx, currentWatching) // 如果是同一只召唤兽,无需操作
		}
	}

	// 2. 设置新的观战召唤兽
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$set": bson.M{
				"is_watching": true,
			},
		},
	})
}

// 设置参战召唤兽
func (s *petStatusService) SetFightingPet(ctx context.Context, pet *model.Pet) error {
	// 1. 先取消当前正在参战的召唤兽
	if currentFighting, err := s.GetFightingPet(ctx, pet.OwnerID); err == nil && currentFighting != nil {
		if currentFighting.ID != pet.ID { // 如果不是同一只召唤兽才需要取消
			_ = s.cancelFighting(ctx, currentFighting)
		} else {
			return s.cancelFighting(ctx, pet) // 如果是同一只召唤兽,无需操作
		}
	}

	// 2. 设置新的参战召唤兽
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$set": bson.M{
				"is_fighting": true,
			},
		},
	})
}

// 取消观战状态
func (s *petStatusService) cancelWatching(ctx context.Context, pet *model.Pet) error {
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$set": bson.M{
				"is_watching": false,
			},
		},
	})
}

// 取消参战状态
func (s *petStatusService) cancelFighting(ctx context.Context, pet *model.Pet) error {
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$set": bson.M{
				"is_fighting": false,
			},
		},
	})
}

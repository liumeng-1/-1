package service

import (
	"context"
	"fmt"

	"server/services/game/internal/common/cache"
	"server/services/game/internal/modules/pet/config"

	"server/services/game/internal/modules/pet/model"

	"go.mongodb.org/mongo-driver/bson"
)

type PetStorageService interface {
	// 将宠物放入仓库
	StorePet(ctx context.Context, pet *model.Pet) error
	// 从仓库取出宠物
	TakePet(ctx context.Context, pet *model.Pet) error
	// 获取仓库中的宠物列表
	GetStoragePets(ctx context.Context, ownerID uint32, page int32) ([]*model.Pet, error)
	// 检查当前携带宠物是否达到上限
	CheckCarryPetLimit(ctx context.Context, ownerID uint32) error
}

type petStorageService struct {
	cache         cache.Cache[uint32, *model.Pet]
	guardianCache cache.Cache[uint32, *model.Guardian]
	config        *config.Config
}

func NewPetStorageService(cache cache.Cache[uint32, *model.Pet], guardianCache cache.Cache[uint32, *model.Guardian], config *config.Config) PetStorageService {
	return &petStorageService{
		cache:         cache,
		guardianCache: guardianCache,
		config:        config,
	}
}

// StorePet 将宠物放入仓库
func (s *petStorageService) StorePet(ctx context.Context, pet *model.Pet) error {
	// 1. 检查宠物状态
	if pet.IsFighting {
		return fmt.Errorf("召唤兽在战斗中,无法放入仓库")
	}
	if pet.IsWatching {
		return fmt.Errorf("召唤兽在观看中,无法放入仓库")
	}
	if pet.InStorage {
		return fmt.Errorf("召唤兽已在仓库中")
	}

	// 2. 获取玩家的仓库容量
	guardian, err := s.guardianCache.Get(ctx, pet.OwnerID)
	if err != nil {
		return fmt.Errorf("获取玩家信息失败: %v", err)
	}

	// 3. 检查仓库是否已满
	pets, err := s.GetStoragePets(ctx, pet.OwnerID, 0)
	if err != nil {
		return fmt.Errorf("获取仓库信息失败: %v", err)
	}

	maxCapacity := guardian.StorageCapacity * 7 // 每页7个
	if int32(len(pets)) >= maxCapacity {
		return fmt.Errorf("仓库已满")
	}

	// 5. 保存更新
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$set": bson.M{
				"in_storage": true,
			},
		},
	})
}

// TakePet 从仓库取出宠物
func (s *petStorageService) TakePet(ctx context.Context, pet *model.Pet) error {
	// 1. 检查宠物是否在仓库中
	if !pet.InStorage {
		return fmt.Errorf("该宠物不在仓库中")
	}

	if err := s.CheckCarryPetLimit(ctx, pet.OwnerID); err != nil {
		return err
	}
	// 6. 保存更新
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$set": bson.M{
				"in_storage": false,
			},
		},
	})
}

// GetStoragePets 获取仓库中的宠物列表
func (s *petStorageService) GetStoragePets(ctx context.Context, ownerID uint32, page int32) ([]*model.Pet, error) {
	// 每页显示的宠物数量
	const pageSize = 7

	// 计算分页
	skip := page * pageSize

	// 查询该玩家仓库中的宠物
	pets, err := s.cache.Find(ctx, bson.M{
		"owner_id":   ownerID,
		"in_storage": true,
	}, &cache.FindOption{
		Skip:  int64(skip),
		Limit: int64(pageSize),
	})

	if err != nil {
		return nil, err
	}

	return pets, nil
}

// CheckCarryPetLimit 检查当前携带宠物是否达到上限
func (s *petStorageService) CheckCarryPetLimit(ctx context.Context, ownerID uint32) error {
	// 1. 获取玩家信息
	guardian, err := s.guardianCache.Get(ctx, ownerID)
	if err != nil {
		return fmt.Errorf("获取玩家信息失败: %v", err)
	}

	// 2. 获取当前携带的宠物数量
	pets, err := s.cache.Find(ctx, bson.M{
		"owner_id":   ownerID,
		"in_storage": false,
	}, nil)
	if err != nil {
		return fmt.Errorf("获取宠物列表失败: %v", err)
	}

	// 3. 判断是否达到上限
	if int32(len(pets)) >= guardian.GetMaxPetCount() {
		return fmt.Errorf("携带宠物数量达到上限")
	}
	return nil
}

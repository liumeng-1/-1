package service

import (
	"context"
	"fmt"
	"server/services/game/internal/common/cache"
	"server/services/game/internal/modules/pet/config"

	"server/services/game/internal/modules/pet/model"

	"go.mongodb.org/mongo-driver/bson"
)

var _ PetGrowthService = (*petGrowthService)(nil)

type PetGrowthService interface {
	// 增加经验
	AddExp(ctx context.Context, pet *model.Pet, playerLevel int32, exp int64) error
	// 扣除经验
	SubExp(ctx context.Context, pet *model.Pet, exp int64) error
	// 降级处理
	Degrade(ctx context.Context, pet *model.Pet, playerLevel int32) error

	// 提升资质
	UpgradeAptitude(ctx context.Context, pet *model.Pet) error
	// 增加灵性
	AddSpirit(ctx context.Context, pet *model.Pet) error
	// 提升成长
	UpgradeGrowth(ctx context.Context, pet *model.Pet) error

	// 特性
	ChangeCharacter(ctx context.Context, pet *model.Pet) error
}

type petGrowthService struct {
	cache  cache.Cache[uint32, *model.Pet]
	config *config.Config
}

func NewPetGrowthService(cache cache.Cache[uint32, *model.Pet], config *config.Config) *petGrowthService {
	return &petGrowthService{cache: cache, config: config}
}

// AddExp 增加经验
func (s *petGrowthService) AddExp(ctx context.Context, pet *model.Pet, playerLevel int32, exp int64) error {

	// 检查等级限制
	if pet.Level > playerLevel+5 {
		return fmt.Errorf("召唤兽等级超过玩家等级5级,无法获得经验")
	}
	if exp < 0 {
		return fmt.Errorf("经验值不能为负数")
	}
	// 增加经验
	pet.Exp += exp

	// 检查是否升级
	for pet.Exp >= pet.MaxExp && pet.Level <= s.config.MaxLevel {
		pet.LevelUp(s.config.CalculateMaxExp)
		pet.RefreshAttrs()
	}
	return s.cache.Set(ctx, pet.ID, pet)
}

// SubExp 扣除经验
func (s *petGrowthService) SubExp(ctx context.Context, pet *model.Pet, exp int64) error {

	if exp < 0 {
		return fmt.Errorf("经验值不能为负数")
	}
	if pet.Exp-exp < 0 {
		exp = pet.Exp
	}
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"exp": -exp,
			},
		},
	})
}

// Degrade 降级处理
func (s *petGrowthService) Degrade(ctx context.Context, pet *model.Pet, playerLevel int32) error {

	// 计算新等级 = 玩家等级 + 10
	newLevel := playerLevel + 10
	if newLevel >= pet.Level {
		return fmt.Errorf("降级等级必须小于当前等级")
	}

	// 设置新等级
	pet.Level = newLevel
	pet.Exp = 0
	maxExp := s.config.CalculateMaxExp(newLevel)
	pet.MaxExp = maxExp
	pet.ResetAttrs()
	pet.RefreshAttrs()

	// 由重置属性点事件去保存数据
	return s.cache.Set(ctx, pet.ID, pet)
}

// 提升资质
func (s *petGrowthService) UpgradeAptitude(ctx context.Context, pet *model.Pet) error {

	return s.cache.Set(ctx, pet.ID, pet)
}

// 增加灵性
func (s *petGrowthService) AddSpirit(ctx context.Context, pet *model.Pet) error {

	return s.cache.Set(ctx, pet.ID, pet)
}

// 提升成长
func (s *petGrowthService) UpgradeGrowth(ctx context.Context, pet *model.Pet) error {

	return s.cache.Set(ctx, pet.ID, pet)
}

// 改变特性
func (s *petGrowthService) ChangeCharacter(ctx context.Context, pet *model.Pet) error {

	return s.cache.Set(ctx, pet.ID, pet)
}

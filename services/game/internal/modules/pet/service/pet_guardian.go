//宠物和召唤兽有区别 召唤兽是玩家可以拥有的 宠物是玩家可以携带的

package service

import (
	"context"
	"server/services/game/internal/common/cache"
	"server/services/game/internal/modules/pet/config"
	"server/services/game/internal/modules/pet/model"

	"go.mongodb.org/mongo-driver/bson"
)

var _ PetGuardianService = (*petGuardianService)(nil)

// 玩家宠物服务
type PetGuardianService interface {

	//增加耐力
	AddEndurance(ctx context.Context, guardian *model.Guardian, amount int32) error
	//扣除耐力
	SubEndurance(ctx context.Context, guardian *model.Guardian, amount int32) error
}
type petGuardianService struct {
	cache  cache.Cache[uint32, *model.Guardian]
	config *config.Config
}

func NewPetGuardianService(cache cache.Cache[uint32, *model.Guardian], config *config.Config) *petGuardianService {
	return &petGuardianService{
		cache:  cache,
		config: config,
	}
}

// 增加耐力
func (s *petGuardianService) AddEndurance(ctx context.Context, guardian *model.Guardian, amount int32) error {
	if guardian.Endurance+amount > guardian.MaxEndurance {
		amount = guardian.MaxEndurance - guardian.Endurance
	}
	return s.cache.Update(ctx, guardian.ID, guardian, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"endurance": amount,
			},
		},
	})
}

// 扣除耐力
func (s *petGuardianService) SubEndurance(ctx context.Context, guardian *model.Guardian, amount int32) error {

	if guardian.Endurance-amount < 0 {
		amount = guardian.Endurance
	}
	return s.cache.Update(ctx, guardian.ID, guardian, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"endurance": -amount,
			},
		},
	})
}

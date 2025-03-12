package service

import (
	"context"
	"fmt"
	"server/services/game/internal/common/cache"

	"server/services/game/internal/modules/pet/model"


	"go.mongodb.org/mongo-driver/bson"
)

var _ PetStateService = (*petStateService)(nil)

type PetStateService interface {
	// 增加气血
	AddHP(ctx context.Context, pet *model.Pet, hp int32) error
	// 扣除气血
	SubHP(ctx context.Context, pet *model.Pet, hp int32) error
	// 增加魔法
	AddMP(ctx context.Context, pet *model.Pet, mp int32) error
	// 扣除魔法
	SubMP(ctx context.Context, pet *model.Pet, mp int32) error
	// 治疗宠物(恢复气血和魔法)
	Heal(ctx context.Context, pet *model.Pet) error

	// 恢复忠诚度
	HealLoyalty(ctx context.Context, pet *model.Pet) error
	// 扣除忠诚
	SubLoyalty(ctx context.Context, pet *model.Pet, loyalty int32) error
	// 获取治疗费用
	GetHealCost(ctx context.Context, pet *model.Pet, healType int32) int64
	// 完全治疗(恢复气血、魔法和忠诚)
	HealAll(ctx context.Context, pet *model.Pet) error

	// 增加寿命
	AddLife(ctx context.Context, pet *model.Pet, life int32) error
	// 扣除寿命
	SubLife(ctx context.Context, pet *model.Pet, life int32) error
	
}


type petStateService struct {
	cache cache.Cache[uint32, *model.Pet]
}

func NewPetStateService(cache cache.Cache[uint32, *model.Pet]) *petStateService {
	return &petStateService{cache: cache}
}

// AddHP 增加气血
func (s *petStateService) AddHP(ctx context.Context, pet *model.Pet, hp int32) error {

	if hp < 0 {
		return fmt.Errorf("气血值不能为负数")
	}
	if pet.HP+hp > pet.MaxHP {
		hp = pet.MaxHP - pet.HP
	}
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"hp": hp,
			},
		},
	})

}

// AddMP 增加魔法
func (s *petStateService) AddMP(ctx context.Context, pet *model.Pet, mp int32) error {

	if mp < 0 {
		return fmt.Errorf("魔法值不能为负数")
	}
	if pet.MP+mp > pet.MaxMP {
		mp = pet.MaxMP - pet.MP
	}
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"mp": mp,
			},
		},
	})
}

// Heal 治疗宠物(恢复气血和魔法)
func (s *petStateService) Heal(ctx context.Context, pet *model.Pet) error {

	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$set": bson.M{
				"hp": pet.MaxHP,
				"mp": pet.MaxMP,
			},
		},
	})
}



// HealLoyalty 恢复忠诚度
func (s *petStateService) HealLoyalty(ctx context.Context, pet *model.Pet) error {

	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$set": bson.M{
				"loyalty": model.MaxLoyalty,
			},
		},
	})
}

// SubLoyalty 扣除忠诚
func (s *petStateService) SubLoyalty(ctx context.Context, pet *model.Pet, loyalty int32) error {

	if loyalty < 0 {
		return fmt.Errorf("忠诚度不能为负数")
	}
	if loyalty > pet.Loyalty {
		loyalty = pet.Loyalty
	}

	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"loyalty": -loyalty,
			},
		},
	})
}

// GetHealCost 获取治疗费用
func (s *petStateService) GetHealCost(ctx context.Context, pet *model.Pet, healType int32) int64 {
	return pet.GetHealCost(healType)
}

// HealAll 完全治疗(恢复气血、魔法和忠诚)
func (s *petStateService) HealAll(ctx context.Context, pet *model.Pet) error {
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"hp":      pet.MaxHP,
			"mp":      pet.MaxMP,
			"loyalty": model.MaxLoyalty,
		},
	})
}

// SubHP 扣除气血
func (s *petStateService) SubHP(ctx context.Context, pet *model.Pet, hp int32) error {

	if hp < 0 {
		return fmt.Errorf("气血值不能为负数")
	}
	if pet.HP-hp < 0 {
		hp = pet.HP
	}
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"hp": -hp,
			},
		},
	})
}

// SubMP 扣除魔法
func (s *petStateService) SubMP(ctx context.Context, pet *model.Pet, mp int32) error {

	if mp < 0 {
		return fmt.Errorf("魔法值不能为负数")
	}
	if pet.MP-mp < 0 {
		mp = pet.MP
	}
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"mp": -mp,
			},
		},
	})
}

// AddLife 增加寿命
func (s *petStateService) AddLife(ctx context.Context, pet *model.Pet, life int32) error {

	if life < 0 {
		return fmt.Errorf("寿命值不能为负数")
	}
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"life": life,
			},
		},
	})
}

// SubLife 扣除寿命
func (s *petStateService) SubLife(ctx context.Context, pet *model.Pet, life int32) error {

	if life < 0 {
		return fmt.Errorf("寿命值不能为负数")
	}
	if pet.Life-life < 0 {
		life = pet.Life
	}
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{"$inc": bson.M{"life": -life}},
	})
}


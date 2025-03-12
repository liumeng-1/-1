package service

import (
	"context"
	"fmt"
	"server/services/game/internal/common/cache"

	"server/services/game/internal/modules/pet/model"
	
)

var _ PetAttributeService = (*petAttributeService)(nil)

type PetAttributeService interface {
	// 重置属性
	ResetAttrs(ctx context.Context, pet *model.Pet) error
	// 分配属性点
	AddPoints(ctx context.Context, pet *model.Pet, points [5]int32) error
	// 改变五行
	ChangeElement(ctx context.Context, pet *model.Pet, element model.Element) error
}

type petAttributeService struct {
	cache cache.Cache[uint32, *model.Pet]
}

func NewPetAttributeService(cache cache.Cache[uint32, *model.Pet]) *petAttributeService {
	return &petAttributeService{cache: cache}
}

// ResetAttrs 重置属性
func (s *petAttributeService) ResetAttrs(ctx context.Context, pet *model.Pet) error {

	pet.ResetAttrs()
	pet.RefreshAttrs()
	return s.cache.Set(ctx, pet.ID, pet)
}

// AddPoints 分配属性点
func (s *petAttributeService) AddPoints(ctx context.Context, pet *model.Pet, points [5]int32) error {

	// 1. 验证点数是否合法
	// 1. 验证点数是否合法
	totalPoints := int32(0)
	for _, point := range points {
		if point < 0 {
			return fmt.Errorf("属性点不能为负数")
		}
		totalPoints += point
	}

	// 2. 验证潜能是否足够
	if totalPoints > pet.Potential {
		return fmt.Errorf("潜能点不足")
	}
	pet.AddPoints(points)
	pet.RefreshAttrs()
	// 保存更新
	return s.cache.Set(ctx, pet.ID, pet)
}

// ChangeElement 改变五行
func (s *petAttributeService) ChangeElement(ctx context.Context, pet *model.Pet, element model.Element) error {
	pet.Element = element
	pet.RefreshAttrs()
	return s.cache.Set(ctx, pet.ID, pet)
}

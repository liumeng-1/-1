package service

import (
	"context"
	"fmt"
	"server/services/game/internal/common/cache"
	"server/services/game/internal/common/datatable/table"
	"server/services/game/internal/modules/pet/config"

	"server/services/game/internal/modules/pet/model"

	"go.mongodb.org/mongo-driver/bson"
)

var _ PetSkillService = (*petSkillService)(nil)

type PetSkillService interface {
	//学习技能
	LearnSkill(ctx context.Context, pet *model.Pet, skillID int32) error
	//移除技能
	RemoveSkill(ctx context.Context, pet *model.Pet, skillID int32) error
	//添加内丹
	AddDan(ctx context.Context, pet *model.Pet, danID int32) error
	//开启内丹格子
	UnlockDanSlot(ctx context.Context, pet *model.Pet) error
	//移除内丹
	RemoveDan(ctx context.Context, pet *model.Pet, danID int32) error
	//升级内丹
	UpgradeDan(ctx context.Context, pet *model.Pet, danID int32) error
}

type petSkillService struct {
	cache  cache.Cache[uint32, *model.Pet]
	config *config.Config
}

func NewPetSkillService(cache cache.Cache[uint32, *model.Pet], config *config.Config) *petSkillService {
	return &petSkillService{cache: cache, config: config}
}

// LearnSkill 学习技能
func (s *petSkillService) LearnSkill(ctx context.Context, pet *model.Pet, skillID int32) error {

	if table.SkillPet.GetByID(skillID) == nil {
		return fmt.Errorf("技能ID非法")
	}
	if pet.HasSkill(skillID) {
		return fmt.Errorf("该召唤兽已学习该技能")
	}
	// 验证技能数量上限
	if len(pet.Skills) >= int(s.config.MaxSkillCount) {
		return fmt.Errorf("技能数量超过上限")
	}
	pet.Skills = append(pet.Skills, skillID)
	pet.RefreshAttrs()
	// 保存更新
	return s.cache.Set(ctx, pet.ID, pet)
}

// RemoveSkill 移除技能
func (s *petSkillService) RemoveSkill(ctx context.Context, pet *model.Pet, skillID int32) error {

	if !pet.HasSkill(skillID) {
		return fmt.Errorf("技能ID非法")
	}
	// 移除技能
	for i, id := range pet.Skills {
		if id == skillID {
			pet.Skills = append(pet.Skills[:i], pet.Skills[i+1:]...)
			break
		}
	}
	pet.RefreshAttrs()
	// 保存更新
	return s.cache.Set(ctx, pet.ID, pet)
}

// AddDan 添加内丹
func (s *petSkillService) AddDan(ctx context.Context, pet *model.Pet, danID int32) error {

	// 验证是否已学习该内丹
	if pet.HasDan(danID) {
		return fmt.Errorf("该召唤兽已学习该内丹")
	}
	// 验证内丹是否存在
	if table.Dans.GetByID(danID) == nil {
		return fmt.Errorf("内丹配置不存在")
	}

	// 验证内丹数量上限
	if len(pet.Dans) >= int(pet.MaxDanCount) {
		return fmt.Errorf("内丹数量超过上限")
	}
	pet.Dans = append(pet.Dans, model.PetDan{
		ID:    danID,
		Level: 1,
	})
	pet.RefreshAttrs()
	// 保存更新
	return s.cache.Set(ctx, pet.ID, pet)
}

// UnlockDanSlot 开启内丹格子
func (s *petSkillService) UnlockDanSlot(ctx context.Context, pet *model.Pet) error {

	if pet.MaxDanCount >= pet.GetMaxDanCount() {
		return fmt.Errorf("内丹数量超过上限")
	}
	// 3. 保存更新
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"max_dan_count": 1,
			},
		},
	})
}

// RemoveDan 移除内丹
func (s *petSkillService) RemoveDan(ctx context.Context, pet *model.Pet, danID int32) error {

	if !pet.HasDan(danID) {
		return fmt.Errorf("该召唤兽未学习该内丹")
	}
	// 移除内丹
	for i, dan := range pet.Dans {
		if dan.ID == danID {
			pet.Dans = append(pet.Dans[:i], pet.Dans[i+1:]...)
			break
		}
	}
	pet.RefreshAttrs()
	// 保存更新
	return s.cache.Set(ctx, pet.ID, pet)
}

// UpgradeDan 升级内丹
func (s *petSkillService) UpgradeDan(ctx context.Context, pet *model.Pet, danID int32) error {

	for _, dan := range pet.Dans {
		if dan.ID == danID {
			if dan.Level >= s.config.MaxDanLevel {
				return fmt.Errorf("内丹等级超过上限")
			}
			pet.Dans[danID].Level++
			pet.RefreshAttrs()
			// 保存更新
			return s.cache.Set(ctx, pet.ID, pet)
		}
	}

	return fmt.Errorf("该召唤兽未学习该内丹")
}

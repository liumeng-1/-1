package service

import (
	"context"
	"server/services/game/internal/common/cache"
	"server/services/game/internal/modules/pet/model"
)

type Service interface {
	PetStatusService
	PetAttributeService
	PetSkillService
	PetGrowthService
	PetStateService
	PetEquipService
	PetGuardianService
	PetStorageService
	//获取守护兽
	GetGuardian(ctx context.Context, ownerID uint32) (*model.Guardian, error)
	//守护兽改名
	ChangeGuardianName(ctx context.Context, ownerID uint32, name string) (*model.Guardian, error)
	//守护兽观看
	SetGuardianWatch(ctx context.Context, ownerID uint32) (*model.Guardian, error)
	//创建宠物数据
	CreatePet(ctx context.Context, ownerID uint32) error
	//删除宠物数据
	DeletePet(ctx context.Context, ownerID uint32)
	//创建宠物
	AddPet(ctx context.Context, ownerID uint32, modelID int32, petType model.PetType, level int32) (*model.Pet, error)
	//获取宠物
	GetPet(ctx context.Context, id uint32) (*model.Pet, error)
	//删除宠物
	RemovePet(ctx context.Context, pet *model.Pet) error
	//重命名
	Rename(ctx context.Context, pet *model.Pet, name string) error
	//染色
	ChangeDye(ctx context.Context, pet *model.Pet, dyeID int32) error
	//驯养宠物
	Train(ctx context.Context, pet *model.Pet) error
	//查询玩家所有宠物
	GetPets(ctx context.Context, ownerID uint32, opt *cache.FindOption) ([]*model.Pet, error)
}

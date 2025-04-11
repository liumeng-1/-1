package service

import (
	"context"
	"fmt"
	"gale/conf"
	"gale/log"
	"gale/utils/eventbus"
	"server/services/game/internal/common/cache"
	"server/services/game/internal/common/utils"
	"server/services/game/internal/modules/pet/config"

	"server/services/game/internal/modules/pet/model"

	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type PetService struct {
	cache         cache.Cache[uint32, *model.Pet]
	guardianCache cache.Cache[uint32, *model.Guardian]
	config        *config.Config

	PetStatusService
	PetAttributeService
	PetSkillService
	PetGrowthService
	PetStateService
	PetEquipService
	PetGuardianService
	PetStorageService
	eventbus eventbus.Bus
}

func NewPetService(mongoDatabase *mongo.Database, redisClient *redis.Client, eventbus eventbus.Bus) Service {
	petCache, err := cache.NewCache[uint32, *model.Pet](
		cache.WithMongo(mongoDatabase.Collection("pet")),
		cache.WithRedis(redisClient),
		cache.WithLevel(cache.AllLevels),
		cache.WithKeyPrefix("pet"),
		cache.WithExpireTime(time.Hour*24),
	)
	guardianCache, err := cache.NewCache[uint32, *model.Guardian](
		cache.WithMongo(mongoDatabase.Collection("guardian")),
		cache.WithRedis(redisClient),
		cache.WithLevel(cache.AllLevels),
		cache.WithKeyPrefix("guardian"),
		cache.WithExpireTime(time.Hour*24),
	)
	if err != nil {
		panic(err)
	}
	config := new(config.Config)
	if err := conf.LoadAndWatch(fmt.Sprintf("configs/%s.yaml", "pet"), config); err != nil {
		log.Errorf("加载账号配置失败: %v, 使用默认配置", err)
	}
	service := &PetService{
		cache:               petCache,
		guardianCache:       guardianCache,
		config:              config,
		eventbus:            eventbus,
		PetStatusService:    NewPetStatusService(petCache),
		PetAttributeService: NewPetAttributeService(petCache),
		PetSkillService:     NewPetSkillService(petCache, config),
		PetGrowthService:    NewPetGrowthService(petCache, config),
		PetStateService:     NewPetStateService(petCache),
		PetEquipService:     NewPetEquipService(petCache),
		PetGuardianService:  NewPetGuardianService(guardianCache, config),
		PetStorageService:   NewPetStorageService(petCache, guardianCache, config),
	}
	service.RegisterEvent()
	return service
}

// 注册监听
func (s *PetService) RegisterEvent() {
	// 修改参数类型为双指针
	_ = s.eventbus.Subscribe("pet.GetGuardian", func(ownerID uint32, guardian **model.Guardian) {
		*guardian, _ = s.GetGuardian(context.Background(), ownerID) // 通过解引用修改外部指针
	})
	// 修改参数类型为双指针
	_ = s.eventbus.Subscribe("pet.GetWatchingPet", func(ownerID uint32, pet **model.Pet) {
		*pet, _ = s.GetWatchingPet(context.Background(), ownerID) // 通过解引用修改外部指针
	})
	_ = s.eventbus.Subscribe("pet.GetPetsend", func(ownerID uint32, pet *[]*model.Pet) {
		*pet, _ = s.GetPets(context.Background(), ownerID, nil) // 通过解引用修改外部指针
	})
}

func (s *PetService) CreatePet(ctx context.Context, ownerID uint32) error {
	guardian := model.NewGuardian(ownerID, s.config.Guardian.ModelID, s.config.Guardian.Name)
	return s.guardianCache.Set(ctx, guardian.ID, guardian)
}

// 删除宠物数据
func (s *PetService) DeletePet(ctx context.Context, ownerID uint32) {
	if err := s.cache.Delete(ctx, ownerID); err != nil {
		log.Errorf("删除玩家宠物失败: %v", err)
	}
}

// 获取玩家所有宠物
func (s *PetService) GetPets(ctx context.Context, ownerID uint32, opt *cache.FindOption) ([]*model.Pet, error) {
	return s.cache.Find(ctx, bson.M{
		"owner_id": ownerID,
	}, opt) // 改为传递FindOption参数
}

// GetPet 获取宠物
func (s *PetService) GetPet(ctx context.Context, id uint32) (*model.Pet, error) {
	return s.cache.Get(ctx, id)
}

// DeletePet 删除宠物
func (s *PetService) RemovePet(ctx context.Context, pet *model.Pet) error {

	// 1. 检查宠物是否在战斗中
	if pet.IsFighting {
		return fmt.Errorf("召唤兽在战斗中,无法删除")
	}
	if pet.IsWatching {
		return fmt.Errorf("召唤兽观看中无法删除")
	}
	// 2. 检查宠物是否加锁
	if pet.Locked {
		return fmt.Errorf("召唤兽被锁定,无法删除")
	}
	// 3. 从数据库删除(会自动处理缓存)
	return s.cache.Delete(ctx, pet.ID)
}

// 获取守护兽
func (s *PetService) GetGuardian(ctx context.Context, ownerID uint32) (*model.Guardian, error) {
	return s.guardianCache.Get(ctx, ownerID)
}

// 守护兽改名
func (s *PetService) ChangeGuardianName(ctx context.Context, ownerID uint32, name string) (*model.Guardian, error) {
	guardian, err := s.guardianCache.Get(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	if err := utils.ValidatePlayerName(name); err != nil {
		return nil, err
	}
	guardian.Name = name
	return guardian, s.guardianCache.Update(ctx, ownerID, guardian, cache.UpdateOption{
		Update: bson.M{
			"$set": bson.M{
				"name": name,
			},
		},
	})
}

// 守护兽观看
func (s *PetService) SetGuardianWatch(ctx context.Context, ownerID uint32) (*model.Guardian, error) {
	guardian, err := s.guardianCache.Get(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	guardian.IsWatching = !guardian.IsWatching
	return guardian, s.guardianCache.Update(ctx, ownerID, guardian, cache.UpdateOption{
		Update: bson.M{
			"$set": bson.M{
				"is_watching": guardian.IsWatching,
			},
		},
	})
}

// CreatePet 创建宠物
func (s *PetService) AddPet(ctx context.Context, ownerID uint32, modelID int32, petType model.PetType, level int32) (*model.Pet, error) {
	// 检查携带上限
	err := s.PetStorageService.CheckCarryPetLimit(ctx, ownerID)
	if err != nil {
		return nil, err
	}

	// 创建新宠物
	id, err := s.cache.GetNextID(ctx)
	if err != nil {
		return nil, err
	}
	pet, err := model.NewPet(id, ownerID, modelID, petType, level)
	if err != nil {
		return nil, err
	}

	if err := s.cache.Set(ctx, id, pet); err != nil {
		return nil, err
	}

	return pet, nil
}

// Rename 改名
func (s *PetService) Rename(ctx context.Context, pet *model.Pet, name string) error {

	if err := utils.ValidatePlayerName(name); err != nil {
		return err
	}
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$set": bson.M{
				"name": name,
			},
		},
	})
}

// ChangeDye 修改宠物染色
func (s *PetService) ChangeDye(ctx context.Context, pet *model.Pet, dyeID int32) error {

	// 保存更新
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"dye_id": dyeID,
		},
	})
}

// Train 驯养宠物
func (s *PetService) Train(ctx context.Context, pet *model.Pet) error {

	guardian, err := s.guardianCache.Get(ctx, pet.OwnerID)
	if err != nil {
		return err
	}
	if guardian.Endurance <= 0 {
		return fmt.Errorf("召唤兽耐力不足")
	}
	// 检查忠诚度
	if pet.Loyalty < 0 {
		return fmt.Errorf("忠诚度必须大于0")
	}
	if pet.Loyalty >= model.MaxLoyalty {
		return fmt.Errorf("忠诚度必须小于最大忠诚度")
	}
	// 扣除耐力
	if err := s.PetGuardianService.SubEndurance(ctx, guardian, pet.Level/10); err != nil {
		return err
	}
	// 保存更新
	return s.cache.Update(ctx, pet.ID, pet, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"loyalty": 1,
			},
		},
	})
}

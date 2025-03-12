package service

import (
	"context"
	"fmt"
	"gale/conf"
	"gale/log"
	"gale/utils/eventbus"
	"sort"
	"time"

	"server/services/game/internal/common/cache"
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/modules/item/config"

	"server/services/game/internal/modules/item/model"


	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// ItemService 玩家服务
type ItemService struct {
	StorageService
	EquipmentService
	CheckService

	itemCache cache.Cache[uint32, *model.Item]
	bagCache  cache.Cache[uint32, *model.Bag]
	config    *config.Config
	eventbus  eventbus.Bus
}

// 编译期检查是否实现了 Service 接口
var _ Service = (*ItemService)(nil)

// NewItemService 创建玩家服务
func NewItemService(mongoDatabase *mongo.Database, redisClient *redis.Client, eventbus eventbus.Bus) Service {
	bagCache, err := cache.NewCache[uint32, *model.Bag](
		cache.WithMongo(mongoDatabase.Collection("bag")),
		cache.WithRedis(redisClient),
		cache.WithLevel(cache.AllLevels),
		cache.WithKeyPrefix("bag"),
		cache.WithExpireTime(time.Hour*24),
	)
	if err != nil {
		panic(err)
	}

	itemCache, err := cache.NewCache[uint32, *model.Item](
		cache.WithMongo(mongoDatabase.Collection("item")),
		cache.WithRedis(redisClient),
		cache.WithLevel(cache.AllLevels),
		cache.WithKeyPrefix("item"),
		cache.WithExpireTime(time.Hour*24),
	)
	if err != nil {
		panic(err)
	}

	config := new(config.Config)
	if err := conf.LoadAndWatch(fmt.Sprintf("configs/%s.yaml", "item"), config); err != nil {
		log.Errorf("加载物品配置失败: %v, 使用默认配置", err)
	}

	service := &ItemService{
		StorageService:   NewStorageService(bagCache, itemCache, config),
		EquipmentService: NewEquipmentService(bagCache, itemCache),
		CheckService:     NewCheckService(bagCache, itemCache),

		itemCache: itemCache,
		bagCache:  bagCache,
		config:    config,
		eventbus:  eventbus,
	}
	service.RegisterEvent()
	return service
}

// 注册监听
func (s *ItemService) RegisterEvent() {

}

// 获取玩家背包
func (s *ItemService) GetBag(ctx context.Context, playerID uint32) (*model.Bag, error) {
	return s.bagCache.Get(ctx, playerID)
}

// 创建背包
func (s *ItemService) CreateBag(ctx context.Context, playerID uint32) error {
	bag := model.NewBag(playerID)
	return s.bagCache.Set(ctx, playerID, bag)
}

// 删除背包
func (s *ItemService) DeleteBag(ctx context.Context, playerID uint32) {
	if err := s.bagCache.Delete(ctx, playerID); err != nil {
		log.Errorf("删除背包失败: %v", err)
	}
}

// ExchangeItem 交换物品位置
func (s *ItemService) ExchangeItem(ctx context.Context, bag *model.Bag, srcBagType model.BagType, srcSlot int32, dstBagType model.BagType, dstSlot int32) error {
	if srcBagType == dstBagType && srcSlot == dstSlot {
		return nil
	}

	srcItemID := bag.GetSlotItemID(srcBagType, srcSlot)
	dstItemID := bag.GetSlotItemID(dstBagType, dstSlot)
	if srcItemID == 0 {
		return fmt.Errorf("源物品不存在")
	}

	// 获取源物品
	srcItem, err := s.itemCache.Get(ctx, srcItemID)
	if err != nil {
		return err
	}
	// 检查源背包类型限制
	if err := bag.CheckBagTypeRestriction(srcItem.GetItemConfig(), dstBagType); err != nil {
		return err
	}

	if dstItemID == 0 {
		// 目标格子为空,直接交换
		bag.AddSlotItem(dstBagType, dstSlot, srcItemID)
		bag.DeleteSlotItem(srcBagType, srcSlot)
	} else {
		// 获取目标物品
		dstItem, err := s.itemCache.Get(ctx, dstItemID)
		if err != nil {
			return err
		}
		// 检查目标背包类型限制
		if err := bag.CheckBagTypeRestriction(dstItem.GetItemConfig(), srcBagType); err != nil {
			return err
		}

		// 检查是否可以堆叠
		if dstItem.CanStack(srcItem) {
			return s.stackItem(ctx, bag, srcBagType, srcSlot, dstBagType, dstSlot)
		} else {
			// 不可堆叠，直接交换位置
			bag.AddSlotItem(dstBagType, dstSlot, srcItemID)
			bag.AddSlotItem(srcBagType, srcSlot, dstItemID)
		}
	}

	return s.bagCache.Set(ctx, bag.ID, bag)
}

// stackItem 堆叠物品
func (s *ItemService) stackItem(ctx context.Context, bag *model.Bag, srcBagType model.BagType, srcSlot int32, dstBagType model.BagType, dstSlot int32) error {
	// 获取源物品和目标物品
	srcItemID := bag.GetSlotItemID(srcBagType, srcSlot)
	dstItemID := bag.GetSlotItemID(dstBagType, dstSlot)

	if srcItemID == 0 {
		return fmt.Errorf("源物品不存在")
	}
	if dstItemID == 0 {
		return fmt.Errorf("目标物品不存在")
	}

	// 获取源物品和目标物品的详细信息
	srcItem, err := s.itemCache.Get(ctx, srcItemID)
	if err != nil {
		return fmt.Errorf("获取源物品失败: %v", err)
	}

	dstItem, err := s.itemCache.Get(ctx, dstItemID)
	if err != nil {
		return fmt.Errorf("获取目标物品失败: %v", err)
	}

	// 检查是否可以堆叠
	if !dstItem.CanStack(srcItem) {
		return fmt.Errorf("物品不能堆叠")
	}

	// 计算堆叠后的总数量
	totalCount := srcItem.Count + dstItem.Count

	// 获取最大堆叠数量
	itemConfig := srcItem.GetItemConfig()
	if itemConfig == nil {
		return fmt.Errorf("物品配置不存在")
	}
	maxStack := s.config.ItemConfig.MaxStack

	if totalCount <= maxStack {
		// 情况1: 总数量未超过堆叠上限
		// 更新目标物品数量
		if err := s.itemCache.Update(ctx, dstItem.ID, dstItem, cache.UpdateOption{
			Update: bson.M{
				"$set": bson.M{"count": totalCount},
			},
		}); err != nil {
			return fmt.Errorf("更新物品数量失败: %v", err)
		}
		// 删除源物品
		bag.DeleteSlotItem(srcBagType, srcSlot)
		if err := s.itemCache.Delete(ctx, srcItem.ID); err != nil {
			return fmt.Errorf("删除源物品失败: %v", err)
		}
	} else {
		// 情况2: 总数量超过堆叠上限
		// 更新目标物品数量为最大堆叠数
		if err := s.itemCache.Update(ctx, dstItem.ID, dstItem, cache.UpdateOption{
			Update: bson.M{
				"$set": bson.M{"count": maxStack},
			},
		}); err != nil {
			return fmt.Errorf("更新目标物品数量失败: %v", err)
		}

		// 更新源物品数量为剩余数量
		remainCount := totalCount - maxStack
		if err := s.itemCache.Update(ctx, srcItem.ID, srcItem, cache.UpdateOption{
			Update: bson.M{
				"$set": bson.M{"count": remainCount},
			},
		}); err != nil {
			return fmt.Errorf("更新源物品数量失败: %v", err)
		}
	}

	// 保存背包更改
	return s.bagCache.Set(ctx, bag.ID, bag)
}

// GetSellPrice 获取物品出售价格
func (s *ItemService) GetSellPrice(ctx context.Context, playerID uint32, slot int32, bagType model.BagType) (uint32, error) {

	bag, err := s.bagCache.Get(ctx, playerID)
	if err != nil {
		return 0, err
	}
	// 检查格子并获取物品ID
	itemID := bag.GetSlotItemID(bagType, slot)
	if itemID == 0 {
		return 0, fmt.Errorf("物品不存在")
	}

	// 获取物品信息
	item, err := s.itemCache.Get(ctx, itemID)
	if err != nil {
		return 0, err
	}
	return item.GetSellPrice(), nil
}

// ExpandBag 扩充背包
func (s *ItemService) ExpandBag(ctx context.Context, playerID uint32) error {

	bag, err := s.bagCache.Get(ctx, playerID)
	if err != nil {
		return err
	}
	// 检查是否达到最大扩充次数
	if len(bag.Package) >= s.config.BagConfig.MaxBagExpand {
		return fmt.Errorf("背包已达到最大扩充次数")
	}

	//扩充背包
	bag.Package = append(bag.Package, make(map[int32]uint32))
	//保存
	return s.bagCache.Update(ctx, playerID, bag, cache.UpdateOption{
		Update: bson.M{
			"package": bag.Package,
		},
	})

}

// RemoveItem 从指定背包移除物品
func (s *ItemService) RemoveItem(ctx context.Context, playerID uint32, slot int32, bagType model.BagType) error {

	bag, err := s.bagCache.Get(ctx, playerID)
	if err != nil {
		return err
	}
	itemID := bag.GetSlotItemID(bagType, slot)
	if itemID == 0 {
		return fmt.Errorf("物品不存在")
	}
	if _, err := s.itemCache.Get(ctx, itemID); err != nil {
		return err
	}
	bag.DeleteSlotItem(bagType, slot)

	//保存
	if err := s.bagCache.Set(ctx, playerID, bag); err != nil {
		return err
	}
	if err := s.itemCache.Delete(ctx, itemID); err != nil {
		return err
	}
	return nil
}

// AddItem 添加物品到指定背包
func (s *ItemService) AddItem(ctx context.Context, playerID uint32, item *model.Item, bagType model.BagType) error {
	// 1. 参数检查
	if item == nil {
		return fmt.Errorf("物品为空")
	}
	if item.Count <= 0 {
		return fmt.Errorf("物品数量非法")
	}

	// 2. 获取玩家背包
	bag, err := s.bagCache.Get(ctx, playerID)
	if err != nil {
		return fmt.Errorf("获取背包失败: %v", err)
	}

	// 3. 检查背包类型限制
	if err := bag.CheckBagTypeRestriction(item.GetItemConfig(), bagType); err != nil {
		return err
	}

	// 4. 获取物品配置
	itemConfig := item.GetItemConfig()
	if itemConfig == nil {
		return fmt.Errorf("物品配置不存在")
	}

	// 5. 如果物品可堆叠，先尝试堆叠
	if itemConfig.IsAdd {
		// 遍历背包中的物品，尝试堆叠
		for _, existingItemID := range bag.GetSlotItems(bagType) {
			if existingItemID == 0 {
				continue
			}

			existingItem, err := s.itemCache.Get(ctx, existingItemID)
			if err != nil {
				continue
			}

			// 检查是否可以堆叠
			if existingItem.CanStack(item) {
				// 计算堆叠后的总数量
				totalCount := existingItem.Count + item.Count
				maxStack := s.config.ItemConfig.MaxStack

				if totalCount <= maxStack {
					// 可以完全堆叠
					if err := s.itemCache.Update(ctx, existingItem.ID, existingItem, cache.UpdateOption{
						Update: bson.M{
							"$set": bson.M{"count": totalCount},
						},
					}); err != nil {
						return fmt.Errorf("更新物品数量失败: %v", err)
					}
					return nil
				} else if existingItem.Count < maxStack {
					// 部分堆叠
					remainCount := maxStack - existingItem.Count
					// 更新现有物品数量到最大
					if err := s.itemCache.Update(ctx, existingItem.ID, existingItem, cache.UpdateOption{
						Update: bson.M{
							"$set": bson.M{"count": maxStack},
						},
					}); err != nil {
						return fmt.Errorf("更新物品数量失败: %v", err)
					}
					// 更新待添加物品的数量
					item.Count -= remainCount
				}
			}
		}
	}

	// 6. 找到空格子
	emptySlot := bag.GetEmptySlot(bagType)
	if emptySlot == -1 {
		return fmt.Errorf("背包已满")
	}

	// 7. 生成物品ID并保存物品
	itemID, err := s.itemCache.GetNextID(ctx)
	if err != nil {
		return fmt.Errorf("生成物品ID失败: %v", err)
	}
	item.ID = itemID

	if err := s.itemCache.Set(ctx, itemID, item); err != nil {
		return fmt.Errorf("保存物品失败: %v", err)
	}

	// 8. 更新背包
	bag.AddSlotItem(bagType, emptySlot, itemID)
	if err := s.bagCache.Set(ctx, bag.ID, bag); err != nil {
		return fmt.Errorf("保存背包失败: %v", err)
	}

	return nil
}

// ArrangeInventory 整理背包
func (s *ItemService) ArrangeInventory(ctx context.Context, bag *model.Bag, bagType model.BagType) error {
	// 收集有效物品
	type ItemInfo struct {
		ID      uint32
		Item    *model.Item
		Config  *entity.ItemEntity
		OldSlot int32
	}
	var items []ItemInfo

	// 收集有效物品
	slotItems := bag.GetSlotItems(bagType)
	for slot, itemID := range slotItems {
		if itemID == 0 {
			continue
		}

		item, err := s.itemCache.Get(ctx, itemID)
		if err != nil {
			continue
		}

		items = append(items, ItemInfo{
			ID:      itemID,
			Item:    item,
			Config:  item.GetItemConfig(),
			OldSlot: slot,
		})

		// 先从原位置移除
		bag.DeleteSlotItem(bagType, slot)
	}

	// 按物品类型和ID排序
	sort.Slice(items, func(i, j int) bool {
		if items[i].Config.MainType != items[j].Config.MainType {
			return items[i].Config.MainType < items[j].Config.MainType
		}
		if items[i].Config.SubType != items[j].Config.SubType {
			return items[i].Config.SubType < items[j].Config.SubType
		}
		return items[i].Config.ID < items[j].Config.ID
	})

	// 尝试堆叠相同物品
	var newSlot int32 = 0
	for i := 0; i < len(items); i++ {
		if i+1 < len(items) && items[i].Item.CanStack(items[i+1].Item) {
			// 放入第一个物品
			bag.AddSlotItem(bagType, newSlot, items[i].ID)
			// 尝试堆叠第二个物品
			err := s.stackItem(ctx, bag, bagType, items[i+1].OldSlot, bagType, newSlot)
			if err == nil {
				// 堆叠成功，跳过下一个物品
				i++
			}
		} else {
			// 不能堆叠，直接放入
			bag.AddSlotItem(bagType, newSlot, items[i].ID)
		}
		newSlot++
	}

	return s.bagCache.Set(ctx, bag.ID, bag)
}

// GetBagItems 获取指定背包的所有物品
func (s *ItemService) GetBagItems(ctx context.Context, bag *model.Bag, bagType model.BagType) (map[int32]*model.Item, error) {
	items := make(map[int32]*model.Item)
	slotItems := bag.GetSlotItems(bagType)

	for slot, itemID := range slotItems {
		if itemID == 0 {
			continue
		}
		item, err := s.itemCache.Get(ctx, itemID)
		if err != nil {
			continue
		}
		items[slot] = item
	}

	return items, nil
}

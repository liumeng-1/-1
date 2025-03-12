package service

import (
	"context"
	"fmt"
	"server/services/game/internal/common/cache"
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/modules/item/config"

	"server/services/game/internal/modules/item/model"

	"sort"

	"go.mongodb.org/mongo-driver/bson"
)

var _ StorageService = (*storageService)(nil)

type StorageService interface {
	// GetStorageItem 获取仓库物品
	GetStorageItem(ctx context.Context, bag *model.Bag, page int32, slot int32) (*model.Item, error)
	// GetStorageItems 获取仓库中的所有物品
	GetStorageItems(ctx context.Context, bag *model.Bag) ([]map[int32]*model.Item, error)
	// ExpandStorage 扩充仓库
	ExpandStorage(ctx context.Context, bag *model.Bag) error
	// MoveToStorage 将物品移动到仓库
	MoveToStorage(ctx context.Context, bag *model.Bag, bagType model.BagType, bagSlot int32, page int) error
	// MoveFromStorage 将物品从仓库移动到背包
	MoveFromStorage(ctx context.Context, bag *model.Bag, page int32, storageSlot int32, bagType model.BagType) error
	// ArrangeStorage 整理仓库
	ArrangeStorage(ctx context.Context, bag *model.Bag) error
}

type storageService struct {
	bagCache  cache.Cache[uint32, *model.Bag]
	itemCache cache.Cache[uint32, *model.Item]
	config    *config.Config
}

func NewStorageService(bagCache cache.Cache[uint32, *model.Bag], itemCache cache.Cache[uint32, *model.Item], config *config.Config) *storageService {
	return &storageService{
		bagCache:  bagCache,
		itemCache: itemCache,
		config:    config,
	}
}

// GetStorageItem 获取仓库物品
func (s *storageService) GetStorageItem(ctx context.Context, bag *model.Bag, page int32, slot int32) (*model.Item, error) {

	itemID := bag.GetStorageItemID(page, slot)
	if itemID == 0 {
		return nil, nil
	}

	return s.itemCache.Get(ctx, itemID)
}

// GetStorageItems 获取仓库中的所有物品
func (s *storageService) GetStorageItems(ctx context.Context, bag *model.Bag) ([]map[int32]*model.Item, error) {
	storageItems := make([]map[int32]*model.Item, 0)

	for page := range bag.Storage {
		items := make(map[int32]*model.Item)
		for slot, itemID := range bag.Storage[page] {
			item, err := s.itemCache.Get(ctx, itemID)
			if err != nil {
				continue
			}
			items[slot] = item
		}
		storageItems = append(storageItems, items)
	}
	return storageItems, nil
}

// ExpandStorage 扩充仓库
func (s *storageService) ExpandStorage(ctx context.Context, bag *model.Bag) error {

	// 检查是否达到最大页数
	if len(bag.Storage) >= int(s.config.StorageConfig.MaxStoragePages) {
		return fmt.Errorf("仓库已达到最大页数")
	}
	// 扩充仓库页数
	bag.Storage = append(bag.Storage, make(map[int32]uint32))
	return nil
}

// MoveToStorage 将物品移动到仓库
func (s *storageService) MoveToStorage(ctx context.Context, bag *model.Bag, bagType model.BagType, bagSlot int32, page int) error {

	storageSlot := bag.GetStorageEmptySlot(page)
	if storageSlot == -1 {
		return fmt.Errorf("仓库已满")
	}
	// 检查背包格子
	itemID := bag.GetSlotItemID(bagType, bagSlot)
	if itemID == 0 {
		return fmt.Errorf("背包为空")
	}
	// 获取物品信息
	item, err := s.itemCache.Get(ctx, itemID)
	if err != nil {
		return err
	}
	// 检查物品是否可以存入仓库
	if err := bag.CheckBagTypeRestriction(item.GetItemConfig(), bagType); err != nil {
		return err
	}
	// 移动物品
	bag.Storage[page][storageSlot] = itemID
	bag.DeleteSlotItem(bagType, bagSlot)
	//保存
	return s.bagCache.Set(ctx, bag.ID, bag)
}

// MoveFromStorage 将物品从仓库移动到背包
func (s *storageService) MoveFromStorage(ctx context.Context, bag *model.Bag, page int32, storageSlot int32, bagType model.BagType) error {
	bagSlot := bag.GetEmptySlot(bagType)
	if bagSlot == -1 {
		return fmt.Errorf("背包格子不足")
	}
	// 检查仓库格子
	if bagSlot == -1 {
		return fmt.Errorf("背包格子不足")
	}
	// 检查仓库格子
	itemID := bag.GetStorageItemID(page, storageSlot)
	if itemID == 0 {
		return fmt.Errorf("仓库格子为空")
	}
	// 获取物品信息
	item, err := s.itemCache.Get(ctx, itemID)
	if err != nil {
		return err
	}
	// 检查物品是否可以放入目标背包
	if err := bag.CheckBagTypeRestriction(item.GetItemConfig(), bagType); err != nil {
		return err
	}
	// 移动物品
	bag.Storage[page][storageSlot] = 0
	bag.AddSlotItem(bagType, bagSlot, itemID)
	//保存
	return s.bagCache.Set(ctx, bag.ID, bag)

}

// ArrangeStorage 整理仓库
func (s *storageService) ArrangeStorage(ctx context.Context, bag *model.Bag) error {

	// 收集物品信息
	type ItemInfo struct {
		Item    *model.Item
		Config  *entity.ItemEntity
		Page    int
		OldSlot int32
	}
	var items []ItemInfo
	length := len(bag.Storage)
	// 收集有效物品
	for page := range bag.Storage {
		for slot, itemID := range bag.Storage[page] {
			if itemID != 0 {
				item, err := s.itemCache.Get(ctx, itemID)
				if err != nil {
					continue
				}
				itemConfig := item.GetItemConfig()
				if itemConfig == nil {
					continue
				}
				items = append(items, ItemInfo{
					Item:    item,
					Config:  itemConfig,
					Page:    page,
					OldSlot: slot,
				})
			}
		}
	}

	// 按照规则排序:
	// 1. 主类型升序
	// 2. 同主类型下,按子类型升序
	// 3. 同主类型同子类型下,按物品ID升序
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Config.MainType != items[j].Config.MainType {
			return items[i].Config.MainType < items[j].Config.MainType
		}
		if items[i].Config.SubType != items[j].Config.SubType {
			return items[i].Config.SubType < items[j].Config.SubType
		}
		return items[i].Item.ID < items[j].Item.ID
	})

	// 清空仓库
	bag.Storage = []map[int32]uint32{}
	for i := 0; i < length; i++ {
		bag.Storage = append(bag.Storage, make(map[int32]uint32))
	}

	// 重新放置物品
	for i, info := range items {
		slot := bag.GetStorageEmptySlot(i)
		if slot == -1 {
			continue
		}
		bag.Storage[i][slot] = info.Item.ID
	}
	//保存
	return s.bagCache.Update(ctx, bag.ID, bag, cache.UpdateOption{
		Update: bson.M{
			"storage": bag.Storage,
		},
	})
}

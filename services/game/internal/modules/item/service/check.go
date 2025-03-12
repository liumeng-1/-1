package service

import (
	"context"
	"server/services/game/internal/common/cache"
	"server/services/game/internal/modules/item/model"
	"sync"
	"time"
)

var _ CheckService = (*checkService)(nil)

type CheckService interface {
	// CheckExpiredItems 检查并删除过期物品
	CheckExpiredItems(ctx context.Context, bag *model.Bag) error
}

type checkService struct {
	bagCache  cache.Cache[uint32, *model.Bag]
	itemCache cache.Cache[uint32, *model.Item]
}

func NewCheckService(bagCache cache.Cache[uint32, *model.Bag], itemCache cache.Cache[uint32, *model.Item]) *checkService {
	return &checkService{
		bagCache:  bagCache,
		itemCache: itemCache,
	}
}

// checkExpiredItem 检查单个物品是否过期并处理
func (s *checkService) checkExpiredItem(ctx context.Context, itemID uint32, now int64) bool {
	if itemID == 0 {
		return false
	}
	item, err := s.itemCache.Get(ctx, itemID)
	if err != nil {
		return false
	}
	if item.ExpireTime > 0 && item.ExpireTime <= now {
		s.itemCache.Delete(ctx, itemID)
		return true
	}
	return false
}

// checkMapItems 检查map类型背包的过期物品
func (s *checkService) checkMapItems(ctx context.Context, items map[int32]uint32, now int64) {
	for slot, itemID := range items {
		if s.checkExpiredItem(ctx, itemID, now) {
			delete(items, slot)
		}
	}
}

// checkArrayItems 检查数组类型背包的过期物品
func (s *checkService) checkArrayItems(ctx context.Context, items []uint32, now int64) {
	for i, itemID := range items {
		if s.checkExpiredItem(ctx, itemID, now) {
			items[i] = 0
		}
	}
}

// checkPackageItems 检查普通背包的过期物品
func (s *checkService) checkPackageItems(ctx context.Context, bag *model.Bag, now int64) {
	for page := range bag.Package {
		for slot, itemID := range bag.Package[page] {
			if s.checkExpiredItem(ctx, itemID, now) {
				bag.Package[page][slot] = 0
			}
		}
	}
}

// checkStorageItems 检查仓库的过期物品
func (s *checkService) checkStorageItems(ctx context.Context, bag *model.Bag, now int64) {
	for page := range bag.Storage {
		for slot, itemID := range bag.Storage[page] {
			if s.checkExpiredItem(ctx, itemID, now) {
				bag.Storage[page][slot] = 0
			}
		}
	}
}

// CheckExpiredItems 检查并删除过期物品
func (s *checkService) CheckExpiredItems(ctx context.Context, bag *model.Bag) error {
	now := time.Now().Unix()
	var wg sync.WaitGroup
	wg.Add(8) // 8个并发任务

	// 检查普通背包
	go func() {
		defer wg.Done()
		s.checkPackageItems(ctx, bag, now)
	}()

	// 检查行囊
	go func() {
		defer wg.Done()
		s.checkMapItems(ctx, bag.Baggage, now)
	}()

	// 检查任务背包
	go func() {
		defer wg.Done()
		s.checkMapItems(ctx, bag.TaskBag, now)
	}()

	// 检查法宝背包
	go func() {
		defer wg.Done()
		s.checkMapItems(ctx, bag.TalismanBag, now)
	}()

	// 检查装备栏
	go func() {
		defer wg.Done()
		s.checkArrayItems(ctx, bag.Equipment[:], now)
	}()

	// 检查首饰栏
	go func() {
		defer wg.Done()
		s.checkArrayItems(ctx, bag.Ornaments[:], now)
	}()

	// 检查时装栏
	go func() {
		defer wg.Done()
		s.checkArrayItems(ctx, bag.Fashion[:], now)
	}()

	// 检查仓库
	go func() {
		defer wg.Done()
		s.checkStorageItems(ctx, bag, now)
	}()

	// 等待所有检查完成
	wg.Wait()

	// 保存背包更新
	return s.bagCache.Set(ctx, bag.ID, bag)
}

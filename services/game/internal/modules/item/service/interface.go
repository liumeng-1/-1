package service

import (
	"context"
	"server/services/game/internal/modules/item/model"
)

// Service 物品服务接口
type Service interface {
	StorageService
	EquipmentService
	CheckService
	//创建背包
	CreateBag(ctx context.Context, playerID uint32) error
	//删除背包
	DeleteBag(ctx context.Context, playerID uint32)
	GetBag(ctx context.Context, playerID uint32) (*model.Bag, error)
	// ExchangeItem 交换物品位置
	ExchangeItem(ctx context.Context, bag *model.Bag, srcBagType model.BagType, srcSlot int32, dstBagType model.BagType, dstSlot int32) error
	// GetSellPrice 获取物品出售价格
	GetSellPrice(ctx context.Context, playerID uint32, slot int32, bagType model.BagType) (uint32, error)
	// ExpandBag 扩充背包
	ExpandBag(ctx context.Context, playerID uint32) error
	// RemoveItem 移除物品
	RemoveItem(ctx context.Context, playerID uint32, slot int32, bagType model.BagType) error
	// AddItem 添加物品
	AddItem(ctx context.Context, playerID uint32, item *model.Item, bagType model.BagType) error
	// ArrangeInventory 整理背包
	ArrangeInventory(ctx context.Context, bag *model.Bag, bagType model.BagType) error
	// GetBagItems 获取背包物品
	GetBagItems(ctx context.Context, bag *model.Bag, bagType model.BagType) (map[int32]*model.Item, error)
}

package model

import (
	"fmt"
	"server/services/game/internal/common/datatable/entity"
)

const (
	// 默认背包格子数
	DefaultBagSlots int32 = 20
	// 默认行囊格子数
	DefaultStorageSlots int32 = 20
	// 默认任务格子数
	DefaultQuestSlots int32 = 20
	// 默认法宝格子数
	DefaultTalismanSlots int32 = 50
	// 每次扩充格子数
	BagExpandSlots int32 = 20
	// 仓库每页格子数
	StoragePageSlots int32 = 20
)

// 背包类型
type BagType uint8

const (
	// 背包类型
	BagTypeNormal BagType = iota
	// 行囊类型
	BagTypeStorage
	// 任务类型
	BagTypeQuest
	// 法宝类型
	BagTypeTalisman
)

// Inventory 背包
type Bag struct {
	ID        uint32    `bson:"_id"`       // 背包ID 对应的玩家ID
	Equipment [6]uint32 `bson:"equipment"` // 装备栏位,value为物品ID
	Ornaments [4]uint32 `bson:"ornaments"` // 首饰栏位,value为物品ID
	Fashion   [6]uint32 `bson:"fashion"`   // 锦衣栏位,value为物品ID
	Talisman  [4]uint32 `bson:"talisman"`  // 法宝栏位,value为物品

	Package     []map[int32]uint32 `bson:"package"`      // 包裹,value为物品ID
	Baggage     map[int32]uint32   `bson:"baggage"`      // 行囊,value为物品ID
	TaskBag     map[int32]uint32   `bson:"task_bag"`     // 任务背包,value为物品ID
	TalismanBag map[int32]uint32   `bson:"talisman_bag"` // 法宝背包,value为物品ID

	// 仓库系统
	Storage []map[int32]uint32 `bson:"storage"` // 物品列表,value为物品ID

}

// NewInventory 创建背包
func NewBag(playerID uint32) *Bag {
	return &Bag{
		ID: playerID,
		// 初始化装备栏位
		Equipment: [6]uint32{}, // 修改为数组初始化
		Ornaments: [4]uint32{},
		Fashion:   [6]uint32{},
		Talisman:  [4]uint32{},
		// 初始化背包格子
		Package: []map[int32]uint32{
			make(map[int32]uint32), // 包裹1
		},
		Baggage:     make(map[int32]uint32),
		TaskBag:     make(map[int32]uint32),
		TalismanBag: make(map[int32]uint32),

		// 初始化仓库
		Storage: []map[int32]uint32{
			make(map[int32]uint32), // 第0页仓库
			make(map[int32]uint32), // 第1页仓库
			make(map[int32]uint32), // 第2页仓库
		},
	}
}

// 获取仓库格子物品ID
func (b *Bag) GetStorageItemID(page int32, slot int32) uint32 {
	if page < 0 || page >= int32(len(b.Storage)) {
		return 0
	}
	return b.Storage[page][slot]
}

// GetStorageEmptySlot 获取仓库空格子
func (b *Bag) GetStorageEmptySlot(page int) int32 {
	if page < 0 || page >= len(b.Storage) {
		return -1
	}
	maxSlots := StoragePageSlots
	for slot := int32(0); slot < maxSlots; slot++ {
		if b.Storage[page][slot] == 0 {
			return slot
		}
	}
	return -1
}

// GetEmptySlot 获取空格子
func (b *Bag) GetEmptySlot(bagType BagType) int32 {
	switch bagType {
	case BagTypeNormal:
		for i := range b.Package {
			for slot := int32(0); slot < DefaultBagSlots; slot++ {
				if _, exists := b.Package[i][slot]; !exists {
					return b.BagTypeToSlot(int32(i), slot)
				}
			}
		}
	case BagTypeStorage:
		for slot := int32(0); slot < DefaultStorageSlots; slot++ {
			if _, exists := b.Baggage[slot]; !exists {
				return slot
			}
		}
	case BagTypeQuest:
		for slot := int32(0); slot < DefaultQuestSlots; slot++ {
			if _, exists := b.TaskBag[slot]; !exists {
				return slot
			}
		}
	case BagTypeTalisman:
		for slot := int32(0); slot < DefaultTalismanSlots; slot++ {
			if _, exists := b.TalismanBag[slot]; !exists {
				return slot
			}
		}
	}
	return -1
}

// 添加物品
func (b *Bag) AddSlotItem(bagType BagType, slot int32, itemID uint32) {
	switch bagType {
	case BagTypeNormal:
		page, slot := b.SlotToBagType(slot)
		b.Package[page][slot] = itemID
	case BagTypeStorage:
		b.Baggage[slot] = itemID
	case BagTypeQuest:
		b.TaskBag[slot] = itemID
	case BagTypeTalisman:
		b.TalismanBag[slot] = itemID
	}
}

// 删除背包格子物品
func (b *Bag) DeleteSlotItem(bagType BagType, slot int32) {
	switch bagType {
	case BagTypeNormal:
		page, slot := b.SlotToBagType(slot)
		delete(b.Package[page], slot)
	case BagTypeStorage:
		delete(b.Baggage, slot)
	case BagTypeQuest:
		delete(b.TaskBag, slot)
	case BagTypeTalisman:
		delete(b.TalismanBag, slot)
	}
}

// 获取背包格子物品ID
func (b *Bag) GetSlotItemID(bagType BagType, slot int32) uint32 {
	switch bagType {
	case BagTypeNormal:
		page, slot := b.SlotToBagType(slot)
		return b.Package[page][slot]
	case BagTypeStorage:
		return b.Baggage[slot]
	case BagTypeQuest:
		return b.TaskBag[slot]
	case BagTypeTalisman:
		return b.TalismanBag[slot]
	}
	return 0
}

// 背包类型转换格子id //计算方式 页数*格子数+格子数
func (b *Bag) BagTypeToSlot(page, slot int32) int32 {
	return page*DefaultBagSlots + slot
}

// 格子id转换背包类型 //计算方式 页数*格子数+格子数
func (b *Bag) SlotToBagType(slot int32) (int32, int32) {
	page := slot / DefaultBagSlots
	slot = slot % DefaultBagSlots
	return page, slot
}

// checkBagTypeRestriction 检查物品是否可以放入指定背包
func (b *Bag) CheckBagTypeRestriction(item *entity.ItemEntity, bagType BagType) error {
	if item == nil {
		return fmt.Errorf("物品配置错误")
	}
	switch bagType {
	case BagTypeNormal:
		return nil // 普通背包可以放任何物品
	case BagTypeQuest:
		if item.SubType != NonTradeableQuestMaterial {
			return fmt.Errorf("只能放入任务物品")
		}
	case BagTypeTalisman:
		if item.MainType != ItemTypeTalisman {
			return fmt.Errorf("只能放入法宝")
		}
	case BagTypeStorage:
		if item.SubType == NonTradeableQuestMaterial {
			return fmt.Errorf("任务物品不能放入仓库")
		}
	default:
		return fmt.Errorf("无效的背包类型")
	}

	return nil
}

// GetSlotItems 获取指定背包类型的所有物品ID
func (b *Bag) GetSlotItems(bagType BagType) map[int32]uint32 {
	result := make(map[int32]uint32)
	switch bagType {
	case BagTypeNormal:
		// 遍历所有页的背包
		for page := range b.Package {
			// 遍历当前页的所有格子
			for slot, itemID := range b.Package[page] {
				// 将页数和格子转换为统一的格子ID
				unifiedSlot := b.BagTypeToSlot(int32(page), slot)
				result[unifiedSlot] = itemID
			}
		}
		return result
	case BagTypeStorage:
		return b.Baggage
	case BagTypeQuest:
		return b.TaskBag
	case BagTypeTalisman:
		return b.TalismanBag
	default:
		return result
	}
}

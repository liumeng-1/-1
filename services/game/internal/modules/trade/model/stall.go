package model

import (
	"time"
)

// Stall 摊位信息
type Stall struct {
	ID         uint32                `bson:"_id"`
	Name       string                `bson:"name"`        // 摊位名称
	OwnerID    uint32                `bson:"owner_id"`    // 摊主ID
	OwnerName  string                `bson:"owner_name"`  // 摊主名称
	Items      map[uint32]*StallItem `bson:"items"`       // 上架的物品
	Pets       map[uint32]*StallPet  `bson:"pets"`        // 上架的宠物
	CreateTime time.Time             `bson:"create_time"` // 创建时间
	Status     bool                  `bson:"status"`      // 摊位状态
}

// StallItem 摊位物品
type StallItem struct {
	ID       uint32 `bson:"id"`       // 物品ID
	Slot     uint32 `bson:"slot"`     // 物品所在格子
	Price    uint32 `bson:"price"`    // 价格
	Amount   uint32 `bson:"amount"`   // 数量
	Currency string `bson:"currency"` // 货币类型(银两/仙玉)
}

// StallPet 摊位宠物
type StallPet struct {
	ID       uint32 `bson:"id"`       // 宠物ID
	Price    uint32 `bson:"price"`    // 价格
	Currency string `bson:"currency"` // 货币类型(银两/仙玉)
}

package model

import (
	"server/services/game/internal/common/types"

	"google.golang.org/protobuf/proto"
)

// EntityType 实体类型
type EntityType int

const (
	// EntityTypePlayer 玩家实体
	EntityTypePlayer EntityType = iota
	// EntityTypeNPC NPC实体
	EntityTypeNPC
	// EntityTypeMonster 怪物实体
	EntityTypeMonster
	// EntityTypeItem 物品实体
	EntityTypeItem
	// EntityTypeTransporter 传送点实体
	EntityTypeTransporter
	// EntityTypePet 宠物实体
	EntityTypePet
)

// Entity 游戏实体接口
type Entity interface {
	// GetID 获取实体ID
	GetID() uint32
	// GetType 获取实体类型
	GetType() EntityType
	// GetPosition 获取实体位置
	GetPosition() types.Point
	// SetPosition 设置实体位置
	SetPosition(point types.Point)
	// GetMapID 获取实体所在地图ID
	GetMapID() int32
	// SetMapID 设置实体所在地图ID
	SetMapID(mapID int32)
}

// ViewerEntity 有视野感知能力的实体 一般是玩家
type ViewerEntity interface {
	Entity
	// OnEnterView 当实体进入视野时被调用
	OnEnterView(Entity)
	// OnLeaveView 当实体离开视野时被调用
	OnLeaveView(Entity)
	SendMsg(msgID uint32, msg proto.Message)
}

// NotifyHandler 通知处理函数类型
type NotifyHandler func(viewer ViewerEntity)

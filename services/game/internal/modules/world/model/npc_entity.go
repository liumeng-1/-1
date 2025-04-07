package model

import (
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/common/types"
	"sync"
)

// 检查是否满足接口
var _ Entity = (*NPCEntity)(nil)

// NPCEntity NPC实体
type NPCEntity struct {
	sync.RWMutex
	*entity.NpcEntity // 基础NPC数据

}

// NewNPCEntity 创建NPC实体
func NewNPCEntity(data *entity.NpcEntity) *NPCEntity {
	return &NPCEntity{
		NpcEntity: data,
	}
}

// GetID 获取实体ID
func (n *NPCEntity) GetID() uint32 {
	return uint32(n.ID)
}

// GetType 获取实体类型
func (n *NPCEntity) GetType() EntityType {
	return EntityTypeNPC
}

// GetPosition 获取实体位置
func (n *NPCEntity) GetPosition() types.Point {
	n.RLock()
	defer n.RUnlock()
	return types.Point{X: n.PosX, Y: n.PosY}
}

// SetPosition 设置实体位置
func (n *NPCEntity) SetPosition(point types.Point) {
	n.Lock()
	defer n.Unlock()
	n.PosX = point.X
	n.PosY = point.Y
}

// GetMapID 获取实体所在地图ID
func (n *NPCEntity) GetMapID() int32 {
	n.RLock()
	defer n.RUnlock()
	return n.Map
}

// SetMapID 设置实体所在地图ID
func (n *NPCEntity) SetMapID(mapID int32) {
	n.Lock()
	defer n.Unlock()
	n.Map = mapID
}

// GetDirection 获取NPC朝向
func (n *NPCEntity) GetDirection() int32 {
	return n.Direction
}

// GetDialogueID 获取对话ID
func (n *NPCEntity) GetDialogueID() int32 {
	return n.DialogueID
}

// GetEventID 获取事件
func (n *NPCEntity) GetEventID() int32 {
	return n.EventID
}

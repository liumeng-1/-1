package model

import (
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/common/types"
	"sync"
)

// 检查是否满足接口
var _ Entity = (*TransporterEntity)(nil)

// TransporterEntity 传送点实体
type TransporterEntity struct {
	sync.RWMutex
	*entity.TransporterEntity // 基础传送点数据
}

// NewTransporterEntity 创建传送点实体
func NewTransporterEntity(data *entity.TransporterEntity) *TransporterEntity {
	return &TransporterEntity{
		TransporterEntity: data,
	}
}

// GetID 获取实体ID
func (t *TransporterEntity) GetID() uint32 {
	return uint32(t.ID)
}

// GetType 获取实体类型
// 为传送点定义一个专门的类型
func (t *TransporterEntity) GetType() EntityType {
	return EntityTypeTransporter
}

// GetPosition 获取实体位置
func (t *TransporterEntity) GetPosition() types.Point {
	t.RLock()
	defer t.RUnlock()
	return types.Point{X: t.PosX, Y: t.PosY}
}

// SetPosition 设置实体位置
func (t *TransporterEntity) SetPosition(point types.Point) {
	t.Lock()
	defer t.Unlock()
	t.PosX = point.X
	t.PosY = point.Y
}

// GetMapID 获取实体所在地图ID
func (t *TransporterEntity) GetMapID() int32 {
	t.RLock()
	defer t.RUnlock()
	return t.MapID
}

// SetMapID 设置实体所在地图ID
func (t *TransporterEntity) SetMapID(mapID int32) {
	t.Lock()
	defer t.Unlock()
	t.MapID = mapID
}

// GetTargetInfo 获取目标传送信息
func (t *TransporterEntity) GetTargetInfo() (mapID int32, point types.Point) {
	return t.TargetMapID, types.Point{X: t.TargetX, Y: t.TargetY}
}

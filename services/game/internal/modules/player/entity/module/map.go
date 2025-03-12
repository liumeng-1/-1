package module

import (
	"gale/utils/eventbus"
	"server/services/game/internal/common/types"
	"server/services/game/internal/modules/player/model"
	worldModel "server/services/game/internal/modules/world/model"
)

var _ MapModule = (*mapModule)(nil)
var _ worldModel.ViewerEntity = (*mapModule)(nil)

// MapService 玩家地图服务接口
type MapModule interface {
	// 玩家进入地图
	EnterMap() error
	GetID() uint32
	GetType() worldModel.EntityType
	GetPosition() types.Point
	SetPosition(point types.Point)
	GetMapID() int32
	SetMapID(mapID int32)
	OnEnterView(entity worldModel.Entity)
	OnLeaveView(entity worldModel.Entity)
	GetAllEntities() []worldModel.Entity

	
}

// mapModule 玩家地图服务实现
type mapModule struct {
	*model.Player
	notify   NotifyModule // 通知服务
	eventbus eventbus.Bus // 事件总线
	update   UpdeteFunc
}

// NewMapService 创建地图服务
func NewMapModule(player *model.Player, notify NotifyModule, update UpdeteFunc, eventbus eventbus.Bus) MapModule {
	return &mapModule{
		Player:   player,
		notify:   notify,
		update:   update,
		eventbus: eventbus,
	}
}

// EnterMap 玩家进入地图
func (s *mapModule) EnterMap() error {
	s.eventbus.Publish("world.AddEntity", s)

	return nil
}

// GetID 获取实体ID
func (m *mapModule) GetID() uint32 {
	m.RLock()
	defer m.RUnlock()
	return m.ID
}

// GetType 获取实体类型
func (m *mapModule) GetType() worldModel.EntityType {
	return worldModel.EntityTypePlayer
}

// GetPosition 获取实体位置
func (m *mapModule) GetPosition() types.Point {
	m.RLock()
	defer m.RUnlock()
	return types.Point{X: m.Map.PosX, Y: m.Map.PosY}
}

// SetPosition 设置实体位置
func (m *mapModule) SetPosition(point types.Point) {
	m.Lock()
	defer m.Unlock()
	m.Map.PosX = point.X
	m.Map.PosY = point.Y

}

// GetMapID 获取实体所在地图ID
func (m *mapModule) GetMapID() int32 {
	m.RLock()
	defer m.RUnlock()
	return m.Map.MapID
}

// SetMapID 设置实体所在地图ID
func (m *mapModule) SetMapID(mapID int32) {
	m.Lock()
	defer m.Unlock()
	m.Map.MapID = mapID
}

// 实现 ViewerEntity 接口的方法

// OnEnterView 当实体进入视野时被调用
func (m *mapModule) OnEnterView(entity worldModel.Entity) {

	// 这里将来可以添加发送通知的代码
	// 根据实体类型发送不同的通知
}

// OnLeaveView 当实体离开视野时被调用
func (m *mapModule) OnLeaveView(entity worldModel.Entity) {

	// 这里将来可以添加发送通知的代码
	// 根据实体类型发送不同的通知
}

// GetAllEntities 获取地图上所有实体
func (m *mapModule) GetAllEntities() []worldModel.Entity {
	// 通过事件总线获取地图实体
	var entities []worldModel.Entity
	m.eventbus.Publish("world.GetMapEntities", m.GetMapID(), &entities)
	return entities
}


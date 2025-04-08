package module

import (
	"gale/utils/eventbus"
	"server/services/game/internal/common/types"
	"server/services/game/internal/modules/player/model"
	worldModel "server/services/game/internal/modules/world/model"
	"server/services/game/internal/pb"

	"google.golang.org/protobuf/proto"
)

var _ MapModule = (*mapModule)(nil)
var _ worldModel.ViewerEntity = (*mapModule)(nil)

// MapService 玩家地图服务接口
type MapModule interface {
	// 玩家进入地图
	EnterMap() error
	// 玩家离开地图
	LeaveMap()
	// 玩家移动
	MoveTo(point types.Point)
	GetID() uint32
	GetType() worldModel.EntityType
	GetPosition() types.Point
	SetPosition(point types.Point)
	GetMapID() int32
	SetMapID(mapID int32)
	OnEnterView(entity worldModel.Entity)
	OnLeaveView(entity worldModel.Entity)
	SendMsg(msgID uint32, msg proto.Message)
	SetActionState(action int32)
	SetDirection(dir int32)
}

// mapModule 玩家地图服务实现
type mapModule struct {
	*model.Player
	sendMsg     SendMsgFunc  // 发送消息
	eventbus    eventbus.Bus // 事件总线
	update      UpdeteFunc
	ActionState int32 //动作ID
}

// SendMsg implements MapModule.
func (m *mapModule) SendMsg(msgID uint32, msg proto.Message) {
	m.sendMsg(msgID, msg)
}

// NewMapService 创建地图服务
func NewMapModule(player *model.Player, sendMsg SendMsgFunc, update UpdeteFunc, eventbus eventbus.Bus) MapModule {
	return &mapModule{
		Player:   player,
		sendMsg:  sendMsg,
		update:   update,
		eventbus: eventbus,
	}
}

// EnterMap 玩家进入地图
func (m *mapModule) EnterMap() error {
	m.eventbus.Publish("world.AddEntity", m.Map.MapID, m)

	return nil
}

// 离开地图
func (m *mapModule) LeaveMap() {
	m.eventbus.Publish("world.RemoveEntity", m.Map.MapID, m.GetID())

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

// 设置动作
func (m *mapModule) SetActionState(action int32) {
	m.ActionState = action
	m.eventbus.Publish("world.NotifyArea", m.Map.MapID, m, func(viewer worldModel.ViewerEntity) {
		viewer.SendMsg(uint32(pb.MsgID_MSG_ChangeActionResponse), &pb.ChangeActionResponse{
			Id:       m.ID,
			ActionId: m.ActionState,
		})

	})
}

// 获取动作
func (m *mapModule) GetActionState() int32 {
	return m.ActionState
}

// 改变方向
func (m *mapModule) SetDirection(dir int32) {
	m.Map.Direction = dir
	m.eventbus.Publish("world.NotifyArea", m.Map.MapID, m, func(viewer worldModel.ViewerEntity) {
		viewer.SendMsg(uint32(pb.MsgID_MSG_ChangeDirResponse), &pb.ChangeDirResponse{
			Id:        m.ID,
			Direction: m.Map.Direction,
		})

	})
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
	if entity.GetType() == worldModel.EntityTypePlayer {

		player := entity.(*mapModule)
		msg := &pb.PlayerEnterResponse{
			PlayerDisplayInfo: player.ToPlayerDisplayInfo(),
			MapInfo: &pb.MapInfo{
				MapId:     player.Map.MapID,
				Direction: player.Map.Direction,
				X:         player.Map.PosX,
				Y:         player.Map.PosY,
			}}
		msg.PlayerDisplayInfo.ActionId = player.GetActionState()
		m.SendMsg(uint32(pb.MsgID_MSG_PlayerEnterResponse), msg)
	}

}

// OnLeaveView 当实体离开视野时被调用
func (m *mapModule) OnLeaveView(entity worldModel.Entity) {
	m.SendMsg(uint32(pb.MsgID_MSG_EntityLeaveResponse), &pb.EntityLeaveResponse{Id: entity.GetID()})

}

// GetAllEntities 获取地图上所有实体
func (m *mapModule) GetAllEntities() []worldModel.Entity {
	// 通过事件总线获取地图实体
	var entities []worldModel.Entity
	m.eventbus.Publish("world.GetMapEntities", m.GetMapID(), &entities)
	return entities
}

// MoveTo implements MapModule.
func (m *mapModule) MoveTo(point types.Point) {
	m.eventbus.Publish("world.NotifyArea", m.Map.MapID, m, func(viewer worldModel.ViewerEntity) {
		viewer.SendMsg(uint32(pb.MsgID_MSG_MoveResponse), &pb.MoveResponse{
			Id: m.ID,
			X:  point.X,
			Y:  point.Y,
		})

	})
}

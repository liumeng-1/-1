package model

import (
	"server/services/game/internal/pb"
)

// Map 地图数据
type MapInfo struct {
	MapID     int32 `bson:"map_id"`    // 当前地图ID
	X         int32 `bson:"pos_x"`     // X坐标
	Y         int32 `bson:"pos_y"`     // Y坐标
	Direction int32 `bson:"direction"` // 方向
	ActionState    int32    `bson:"-"`  // 动作状态
}

func NewMapInfo(mapid, x, y, dir int32) *MapInfo {
	return &MapInfo{
		MapID:     mapid,
		X:         x,
		Y:         y,
		Direction: dir,
	}
}

func (m *MapInfo) ToProto() *pb.MapInfo {
	return &pb.MapInfo{
		MapId:     m.MapID,
		X:         m.X,
		Y:         m.Y,
		Direction: m.Direction,
		ActionState:    m.ActionState,

	}

}

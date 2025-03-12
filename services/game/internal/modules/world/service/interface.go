package Service

import (
	"server/services/game/internal/common/types"
	"server/services/game/internal/modules/world/model"
)

// Service 世界管理器接口
type Service interface {

	//获取地图
	GetMap(mapID int32) (model.GameMap, bool)
	//获取所有地图
	GetAllMaps() []model.GameMap

	//添加实体
	AddEntity(mapID int32, entity model.Entity) error
	//移除实体
	RemoveEntity(mapID int32, entityID uint32) error
	//更新实体位置
	UpdateEntityPosition(mapID int32, entityID uint32, point types.Point) error
	//获取实体
	GetEntity(mapID int32, entityID uint32) (model.Entity, bool)
	//获取范围内实体
	GetEntitiesInRange(mapID int32, point types.Point, viewRange int32) []model.Entity
	//获取指定类型实体
	GetEntitiesByType(mapID int32, point types.Point, entityType model.EntityType) []model.Entity

	//获取传送点
	GetTransporterByID(mapID int32, transporterID uint32) (*model.TransporterEntity, bool)
	//传送玩家
	Transport(playerID uint32, mapID int32, transporterID uint32) error

	// GetMapEntities 获取地图上所有实体
	GetMapEntities(mapID int32) []model.Entity

	// NotifyArea 通知区域
	NotifyArea(mapID int32, entity model.Entity, handler model.NotifyHandler) error
	//检查当前地图能否组队
	CheckTeam(mapID int32) bool
}

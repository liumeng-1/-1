package Service

import (
	"fmt"
	"gale/conf"
	"gale/log"
	"gale/utils/eventbus"
	"gale/utils/hashmap"
	"path/filepath"
	"sync"

	"server/services/game/internal/common/datatable/table"
	"server/services/game/internal/common/types"
	"server/services/game/internal/modules/world/config"
	"server/services/game/internal/modules/world/model"
)

// 编译期检查是否实现了 IWorldService 接口
var _ Service = (*WorldService)(nil)

// WorldService 世界管理器
type WorldService struct {
	// 地图集合，key为地图ID
	maps     *hashmap.Map[int32, model.GameMap]
	config   *config.Config
	mu       sync.RWMutex // 保护maps的并发安全
	eventbus eventbus.Bus
}

// NewWorldService 创建世界管理器
func NewWorldService(eventbus eventbus.Bus) Service {
	config := new(config.Config)
	if err := conf.LoadAndWatch(fmt.Sprintf("configs/%s.yaml", "map"), config); err != nil {
		log.Errorf("加载地图配置失败: %v, 使用默认配置", err)
	}
	worldService := &WorldService{
		config:   config,
		maps:     hashmap.New[int32, model.GameMap](),
		eventbus: eventbus,
	}

	// 加载所有地图
	if err := worldService.loadAllMaps(); err != nil {
		panic(err)
	}

	// 加载所有NPC
	if err := worldService.loadAllNPCs(); err != nil {
		panic(err)
	}

	// 加载所有传送点
	if err := worldService.loadAllTransporters(); err != nil {
		panic(err)
	}
	//eventbus 监听事件
	worldService.registerEventbus()

	return worldService
}

// eventbus 监听事件
func (w *WorldService) registerEventbus() {
	_ = w.eventbus.Subscribe("world.AddEntity", func(mapID int32, entity model.Entity) {
		if err := w.AddEntity(mapID, entity); err != nil {
			log.Errorf("添加实体到地图失败: %v", err)
		}
	})

	_ = w.eventbus.Subscribe("world.RemoveEntity", func(mapID int32, entityID uint32) {
		if err := w.RemoveEntity(mapID, entityID); err != nil {
			log.Errorf("从地图移除实体失败: %v", err)
		}
	})

	_ = w.eventbus.Subscribe("world.NotifyArea", func(mapID int32, entity model.Entity, handler model.NotifyHandler) {
		if err := w.NotifyArea(mapID, entity, handler); err != nil {
			log.Errorf("区域通知失败: %v", err)
		}
	})
}

// LoadAllMaps 加载所有地图
func (w *WorldService) loadAllMaps() error {
	loadMapCount := 0
	// 遍历map目录下的所有地图文件
	files, mapPath, err := conf.FindDirectoryEntries(w.config.MapPath)
	if err != nil {
		return fmt.Errorf("读取地图目录失败: %v", err)
	}
	mapFiles := make(map[int32]string)
	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".bytes" {
			continue
		}
		// 从文件名获取地图ID
		mapID := int32(0)
		_, err := fmt.Sscanf(file.Name(), "%d.bytes", &mapID)
		if err != nil {
			continue
		}
		mapFiles[mapID] = filepath.Join(mapPath, file.Name())
	}
	// 加载每个地图
	for mapID, mapFile := range mapFiles {
		gameMap, err := model.NewMap(mapID, mapFile)
		if err != nil {
			return err
		}
		w.maps.Set(mapID, gameMap)
		loadMapCount++
	}
	log.Infof("已加载 %d 个地图", loadMapCount)
	return nil
}

// loadAllNPCs 加载所有NPC
func (w *WorldService) loadAllNPCs() error {
	// 从表格获取所有NPC
	npcs := table.Npc.GetList()
	loadNPCCount := 0
	for _, npcData := range npcs {
		// 为每个NPC创建实体
		npc := model.NewNPCEntity(npcData)

		// 添加到对应地图
		err := w.AddEntity(npcData.Map, npc)
		if err != nil {
			log.Errorf("添加NPC %d 到地图 %d 失败: %v", npcData.ID, npcData.Map, err)
			continue
		}
		loadNPCCount++
	}
	log.Infof("已加载 %d 个NPC", loadNPCCount)

	return nil
}

// loadAllTransporters 加载所有传送点
func (w *WorldService) loadAllTransporters() error {
	loadTransporterCount := 0
	// 从表格获取所有传送点
	transporters := table.Transporter.GetList()
	for _, transporterData := range transporters {
		// 为每个传送点创建实体
		transporter := model.NewTransporterEntity(transporterData)

		// 添加到对应地图
		err := w.AddEntity(transporterData.MapID, transporter)
		if err != nil {
			log.Errorf("添加传送点 %d 到地图 %d 失败: %v",
				transporterData.ID, transporterData.MapID, err)
			continue
		}
		loadTransporterCount++
	}
	log.Infof("已加载 %d 个传送点", loadTransporterCount)

	return nil
}

// GetTransporterByID 获取指定传送点
func (w *WorldService) GetTransporterByID(mapID int32, transporterID uint32) (*model.TransporterEntity, bool) {
	// 获取地图
	gameMap, ok := w.GetMap(mapID)
	if !ok {
		return nil, false
	}

	// 获取实体
	entity, ok := gameMap.GetEntity(transporterID)
	if !ok {
		return nil, false
	}

	// 类型断言
	transporter, ok := entity.(*model.TransporterEntity)
	if !ok {
		return nil, false
	}

	return transporter, true
}

// Transport 传送玩家
func (w *WorldService) Transport(playerID uint32, mapID int32, transporterID uint32) error {
	// 获取传送点
	transporter, ok := w.GetTransporterByID(mapID, transporterID)
	if !ok {
		return fmt.Errorf("传送点 %d 不存在", transporterID)
	}

	// 获取玩家当前所在地图
	currentMap, ok := w.GetMap(mapID)
	if !ok {
		return fmt.Errorf("地图 %d 不存在", mapID)
	}

	// 获取玩家实体
	playerEntity, ok := currentMap.GetEntity(playerID)
	if !ok {
		return fmt.Errorf("玩家 %d 不存在", playerID)
	}

	// 获取目标地图
	targetMapId, targetPoint := transporter.GetTargetInfo()
	targetMap, ok := w.GetMap(targetMapId)
	if !ok {
		return fmt.Errorf("目标地图 %d 不存在", targetMapId)
	}

	// 从当前地图移除玩家
	if err := currentMap.RemoveEntity(playerID); err != nil {
		return fmt.Errorf("从地图 %d 移除玩家 %d 失败: %v", mapID, playerID, err)
	}

	// 设置玩家新位置和地图ID
	playerEntity.SetPosition(targetPoint)
	playerEntity.SetMapID(targetMapId)

	// 添加玩家到目标地图
	if err := targetMap.AddEntity(playerEntity); err != nil {
		// 如果添加失败，将玩家放回原地图
		playerEntity.SetMapID(mapID)
		if addBackErr := currentMap.AddEntity(playerEntity); addBackErr != nil {
			log.Errorf("玩家传送失败后无法返回原地图: %v", addBackErr)
		}
		return fmt.Errorf("添加玩家到目标地图失败: %v", err)
	}

	return nil
}

// GetMap 获取地图
func (w *WorldService) GetMap(mapID int32) (model.GameMap, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.maps.Get(mapID)
}

// GetAllMaps 获取所有地图
func (w *WorldService) GetAllMaps() []model.GameMap {
	w.mu.RLock()
	defer w.mu.RUnlock()

	result := make([]model.GameMap, 0)

	w.maps.Range(func(key int32, value model.GameMap) bool {
		result = append(result, value)
		return true
	})

	return result
}

// AddEntity 添加实体到指定地图
func (w *WorldService) AddEntity(mapID int32, entity model.Entity) error {
	// 获取地图
	gameMap, ok := w.GetMap(mapID)
	if !ok {
		return fmt.Errorf("地图 %d 不存在", mapID)
	}

	// 添加实体到地图
	return gameMap.AddEntity(entity)
}

// RemoveEntity 从指定地图移除实体
func (w *WorldService) RemoveEntity(mapID int32, entityID uint32) error {
	// 获取地图
	gameMap, ok := w.GetMap(mapID)
	if !ok {
		return fmt.Errorf("地图 %d 不存在", mapID)
	}

	// 从地图移除实体
	return gameMap.RemoveEntity(entityID)
}

// UpdateEntityPosition 更新实体位置
func (w *WorldService) UpdateEntityPosition(mapID int32, entityID uint32, point types.Point) error {
	// 获取地图
	gameMap, ok := w.GetMap(mapID)
	if !ok {
		return fmt.Errorf("地图 %d 不存在", mapID)
	}

	// 更新实体位置
	return gameMap.UpdateEntityPosition(entityID, point)
}

// GetEntity 获取指定地图中的实体
func (w *WorldService) GetEntity(mapID int32, entityID uint32) (model.Entity, bool) {
	// 获取地图
	gameMap, ok := w.GetMap(mapID)
	if !ok {
		return nil, false
	}

	// 获取实体
	return gameMap.GetEntity(entityID)
}

// GetEntitiesInRange 获取指定范围内的实体
func (w *WorldService) GetEntitiesInRange(mapID int32, point types.Point, viewRange int32) []model.Entity {
	// 获取地图
	gameMap, ok := w.GetMap(mapID)
	if !ok {
		return nil
	}

	// 获取范围内实体
	return gameMap.GetEntitiesInRange(point, viewRange)
}

// GetEntitiesByType 获取指定类型的实体
func (w *WorldService) GetEntitiesByType(mapID int32, point types.Point, entityType model.EntityType) []model.Entity {
	// 获取地图
	gameMap, ok := w.GetMap(mapID)
	if !ok {
		return nil
	}

	// 获取指定类型实体
	return gameMap.GetEntitiesByType(point, entityType)
}

// GetMapEntities 获取地图上所有实体
func (w *WorldService) GetMapEntities(mapID int32) []model.Entity {
	gameMap, ok := w.GetMap(mapID)
	if !ok {
		return nil
	}
	return gameMap.GetAllEntities()
}

// NotifyArea 通知区域
func (w *WorldService) NotifyArea(mapID int32, entity model.Entity, handler model.NotifyHandler) error {
	gameMap, ok := w.GetMap(mapID)
	if !ok {
		return fmt.Errorf("地图 %d 不存在", mapID)
	}
	return gameMap.NotifyArea(entity, handler)
}

// CheckTeam 检查当前地图能否组队
func (w *WorldService) CheckTeam(mapID int32) bool {
	gameMap, ok := w.GetMap(mapID)
	if !ok {
		return false
	}
	return gameMap.CheckTeam()
}

package model

import (
	"encoding/binary"
	"fmt"
	"gale/log"
	"io"
	"math/rand"
	"os"
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/common/datatable/table"
	"server/services/game/internal/common/types"
	"sync"
)

const (
	BlockWidth  = 16
	BlockHeight = 12
)

// GameMap 游戏地图接口
type GameMap interface {
	// 基础功能
	//是否可行走
	IsWalkable(point types.Point) bool
	//获取随机可行走坐标
	GetRandomWalkablePoint() *types.Point
	//获取地图ID
	GetID() int32
	//获取地图宽度
	GetWidth() int32
	//获取地图高度
	GetHeight() int32
	//获取地图名称
	GetName() string

	// AOI相关功能
	//添加实体
	AddEntity(entity Entity) error
	//移除实体
	RemoveEntity(entityID uint32) error
	//更新实体位置
	UpdateEntityPosition(entityID uint32, point types.Point) error
	//获取实体
	GetEntity(entityID uint32) (Entity, bool)
	//获取指定范围内的实体
	GetEntitiesInRange(point types.Point, viewRange int32) []Entity
	//获取指定类型的实体
	GetEntitiesByType(point types.Point, entityType EntityType) []Entity

	// GetAllEntities 获取地图上所有实体
	GetAllEntities() []Entity

	// NotifyArea 通知区域
	NotifyArea(entity Entity, handler NotifyHandler) error
	// CheckTeam 检查当前地图能否组队
	CheckTeam() bool
}

// Map 游戏地图
type Map struct {
	*entity.MapEntity
	walkableBits []uint8      // 位图存储，每个bit表示一个格子
	aoi          *AOIManager  // AOI管理器
	mu           sync.RWMutex // 保护aoi的并发安全
}

// NewMap 创建新地图
func NewMap(mapID int32, mapPath string) (GameMap, error) {
	// 打开地图数据文件
	file, err := os.Open(mapPath)
	if err != nil {
		return nil, fmt.Errorf("打开地图文件失败: %v", err)
	}
	defer file.Close()

	// 读取地图宽度(4字节)
	var width int32
	if err := binary.Read(file, binary.LittleEndian, &width); err != nil {
		return nil, fmt.Errorf("读取地图宽度失败: %v", err)
	}
	// 读取地图高度(4字节)
	var height int32
	if err := binary.Read(file, binary.LittleEndian, &height); err != nil {
		return nil, fmt.Errorf("读取地图高度失败: %v", err)
	}
	// 检查地图尺寸是否有效
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("无效的地图尺寸: %dx%d", width, height)
	}
	// 读取地图数据
	pathData := make([]byte, width*height)
	if _, err := io.ReadFull(file, pathData); err != nil {
		return nil, fmt.Errorf("读取地图数据失败: %v", err)
	}
	mapEntity := table.Map.GetByID(mapID)
	if mapEntity == nil {
		return nil, fmt.Errorf("地图ID %d 不存在", mapID)
	}
	if mapEntity.Width != width || mapEntity.Height != height {
		log.Errorf("地图%d尺寸不匹配: 宽度%d %d高度%d %d", mapEntity.ID, mapEntity.Width, width, mapEntity.Height, height)
		//return nil, fmt.Errorf("地图%d尺寸不匹配: 宽度%d %d高度%d %d", mapEntity.ID, mapEntity.Width, width, mapEntity.Height, height)
	}

	// 计算位图数组大小 (每8个格子占用1个字节，向上取整)
	bitmapSize := (width*height + 7) / 8
	m := &Map{
		MapEntity:    mapEntity,
		walkableBits: make([]uint8, bitmapSize),
	}

	// 填充位图数据
	for i := int32(0); i < width*height; i++ {
		if pathData[i] == 1 {
			// 设置对应位为1（可行走）
			byteIndex := i / 8
			bitOffset := i % 8
			m.walkableBits[byteIndex] |= (1 << bitOffset)
		}
	}

	// 初始化地图分块
	blockRows := m.Height / BlockHeight
	if m.Height%BlockHeight != 0 {
		blockRows++
	}

	blockCols := m.Width / BlockWidth
	if m.Width%BlockWidth != 0 {
		blockCols++
	}

	// 创建AOI管理器，使用并发视野通知
	aoi, err := NewAOIManager(width, height, blockRows, blockCols, WithAsyncViewNotify(), WithViewRange(100))
	if err != nil {
		return nil, fmt.Errorf("创建AOI管理器失败: %v", err)
	}
	m.aoi = aoi

	return m, nil
}

// IsWalkable 检查坐标是否可行走
func (m *Map) IsWalkable(point types.Point) bool {
	if point.X < 0 || point.X >= m.Width || point.Y < 0 || point.Y >= m.Height {
		return false
	}
	// 计算在位图中的位置
	index := point.Y*m.Width + point.X
	byteIndex := index / 8
	bitOffset := index % 8

	// 检查对应的位是否为1
	return (m.walkableBits[byteIndex] & (1 << bitOffset)) != 0
}

// GetRandomWalkablePoint 获取随机可行走坐标
func (m *Map) GetRandomWalkablePoint() *types.Point {
	// 最多尝试100次随机位置
	for i := 0; i < 100; i++ {
		x := rand.Int31n(m.Width)
		y := rand.Int31n(m.Height)

		point := types.Point{X: x, Y: y}
		if m.IsWalkable(point) {
			return &point
		}
	}
	// 如果随机尝试失败，遍历地图寻找第一个可行走位置
	// 为了提高效率，我们从位图中直接查找
	totalSize := m.Width * m.Height
	for i := int32(0); i < totalSize; i++ {
		byteIndex := i / 8
		bitOffset := i % 8

		// 检查当前位是否为1（可行走）
		if (m.walkableBits[byteIndex] & (1 << bitOffset)) != 0 {
			// 计算二维坐标
			x := i % m.Width
			y := i / m.Width
			return &types.Point{X: x, Y: y}
		}
	}
	// 地图中没有可行走的位置
	return &types.Point{}
}

// GetID 获取地图ID
func (m *Map) GetID() int32 {
	return m.ID
}

// GetWidth 获取地图宽度
func (m *Map) GetWidth() int32 {
	return m.Width
}

// GetHeight 获取地图高度
func (m *Map) GetHeight() int32 {
	return m.Height
}

// GetName 获取地图名称
func (m *Map) GetName() string {
	return m.Name
}

// AddEntity 添加实体到地图
func (m *Map) AddEntity(entity Entity) error {
	if entity == nil {
		return fmt.Errorf("实体不能为空")
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	// 设置实体所在地图ID
	entity.SetMapID(m.ID)

	// 添加到AOI管理器
	return m.aoi.AddEntity(entity)
}

// RemoveEntity 从地图中移除实体
func (m *Map) RemoveEntity(entityID uint32) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 获取实体
	entity, ok := m.aoi.GetEntity(entityID)
	if !ok {
		return fmt.Errorf("实体 %d 不存在", entityID)
	}

	// 从AOI管理器中移除
	return m.aoi.RemoveEntity(entity)
}

// UpdateEntityPosition 更新实体位置
func (m *Map) UpdateEntityPosition(entityID uint32, point types.Point) error {
	m.mu.RLock()
	entity, ok := m.aoi.GetEntity(entityID)
	if !ok {
		m.mu.RUnlock()
		return fmt.Errorf("实体 %d 不存在", entityID)
	}
	m.mu.RUnlock()

	// 检查目标位置是否可行走
	if !m.IsWalkable(point) {
		return fmt.Errorf("位置 (%d,%d) 不可行走", point.X, point.Y)
	}

	// 更新实体位置
	entity.SetPosition(point)

	// 更新实体在AOI中的位置
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.aoi.UpdateEntity(entity)
}

// GetEntity 获取实体
func (m *Map) GetEntity(entityID uint32) (Entity, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.aoi.GetEntity(entityID)
}

// GetEntitiesInRange 获取指定范围内的实体
func (m *Map) GetEntitiesInRange(point types.Point, viewRange int32) []Entity {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.aoi.GetEntitiesInRange(point, viewRange)
}

// GetEntitiesByType 获取指定类型的实体
func (m *Map) GetEntitiesByType(point types.Point, entityType EntityType) []Entity {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.aoi.GetEntitiesByType(point, entityType)
}

// GetAllEntities 获取地图上所有实体
func (m *Map) GetAllEntities() []Entity {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var entities []Entity
	// 遍历所有格子收集实体
	m.aoi.grids.Range(func(_ int32, block *MapBlock) bool {
		block.Entities.Range(func(_ uint32, entity Entity) bool {
			entities = append(entities, entity)
			return true
		})
		return true
	})

	return entities
}

// NotifyArea 通知区域
func (m *Map) NotifyArea(entity Entity, handler NotifyHandler) error {
	if entity == nil {
		return fmt.Errorf("实体不能为空")
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.aoi.NotifyArea(entity, handler)
}

// CheckTeam 检查当前地图能否组队
func (m *Map) CheckTeam() bool {
	return m.IsTeam
}

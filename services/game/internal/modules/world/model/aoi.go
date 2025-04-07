package model

import (
	"fmt"
	"gale/utils/hashmap"
	"math"
	"server/services/game/internal/common/types"
	"sync"
)

// MapBlock 地图格子
type MapBlock struct {
	ID       int32                        // 格子ID
	X        int32                        // 格子左上角X坐标
	Y        int32                        // 格子左上角Y坐标
	Entities *hashmap.Map[uint32, Entity] // 当前格子内的实体
}

// NewMapBlock 创建新的地图格子
func NewMapBlock(id, x, y int32) *MapBlock {
	return &MapBlock{
		ID:       id,
		X:        x,
		Y:        y,
		Entities: hashmap.New[uint32, Entity](),
	}
}

// AOIManager AOI管理器，用于管理实体的视野范围
type AOIManager struct {
	minX        int32                          // 区域左边界坐标
	maxX        int32                          // 区域右边界坐标
	minY        int32                          // 区域上边界坐标
	maxY        int32                          // 区域下边界坐标
	cntsX       int32                          // X方向格子数量
	cntsY       int32                          // Y方向格子数量
	gridWidth   int32                          // 格子宽度
	gridHeight  int32                          // 格子高度
	viewRange   int32                          // 默认视野范围
	grids       *hashmap.Map[int32, *MapBlock] // 当前区域中所有格子
	entityGrids *hashmap.Map[uint32, int32]    // 实体所在的格子ID
	useAsync    bool                           // 是否使用异步视野通知
	wg          sync.WaitGroup                 // 等待所有视野通知完成
}

// AOIOption AOI管理器配置选项
type AOIOption func(*AOIManager)

// WithAsyncViewNotify 设置使用异步视野通知
func WithAsyncViewNotify() AOIOption {
	return func(aoi *AOIManager) {
		aoi.useAsync = true
	}
}

// WithViewRange 设置默认视野范围
func WithViewRange(viewRange int32) AOIOption {
	return func(aoi *AOIManager) {
		aoi.viewRange = viewRange
	}
}

// NewAOIManager 创建AOI管理器
func NewAOIManager(width, height int32, blockRows, blockCols int32, options ...AOIOption) (*AOIManager, error) {
	// 参数验证
	if width <= 0 || height <= 0 || blockRows <= 0 || blockCols <= 0 {
		return nil, fmt.Errorf("无效的参数: 地图尺寸=%dx%d, 分块=%dx%d", width, height, blockRows, blockCols)
	}

	// 计算每个格子的宽高
	gridWidth := width / blockCols
	gridHeight := height / blockRows

	if gridWidth <= 0 || gridHeight <= 0 {
		return nil, fmt.Errorf("计算的格子尺寸无效: %dx%d", gridWidth, gridHeight)
	}

	aoi := &AOIManager{
		minX:        0,
		maxX:        width,
		minY:        0,
		maxY:        height,
		cntsX:       blockCols,
		cntsY:       blockRows,
		gridWidth:   gridWidth,
		gridHeight:  gridHeight,
		viewRange:   50, // 默认视野范围50个单位
		grids:       hashmap.New[int32, *MapBlock](),
		entityGrids: hashmap.New[uint32, int32](),
		useAsync:    false, // 默认不使用异步
	}

	// 应用选项
	for _, option := range options {
		option(aoi)
	}

	// 初始化所有格子
	for y := int32(0); y < blockRows; y++ {
		for x := int32(0); x < blockCols; x++ {
			gID := y*blockCols + x
			block := NewMapBlock(
				gID,
				x*gridWidth,
				y*gridHeight,
			)
			aoi.grids.Set(gID, block)
		}
	}
	

	return aoi, nil
}

// GetGIDByPos 通过坐标获取格子ID
func (aoi *AOIManager) GetGIDByPos(point types.Point) int32 {
	// 确保坐标在地图范围内
	if point.X < aoi.minX || point.X >= aoi.maxX || point.Y < aoi.minY || point.Y >= aoi.maxY {
		return -1
	}

	// 计算格子索引
	gridX := point.X / aoi.gridWidth
	gridY := point.Y / aoi.gridHeight

	// 防止越界
	if gridX < 0 {
		gridX = 0
	}
	if gridX >= aoi.cntsX {
		gridX = aoi.cntsX - 1
	}
	if gridY < 0 {
		gridY = 0
	}
	if gridY >= aoi.cntsY {
		gridY = aoi.cntsY - 1
	}

	return gridY*aoi.cntsX + gridX
}

// GetSurroundGridsByGID 获取周围的格子
func (aoi *AOIManager) GetSurroundGridsByGID(gID int32) []*MapBlock {
	if gID < 0 {
		return nil
	}

	// 检查格子ID是否有效
	if _, ok := aoi.grids.Get(gID); !ok {
		return nil
	}

	gridX := gID % aoi.cntsX
	gridY := gID / aoi.cntsX

	// 预分配结果数组
	surroundGrids := make([]*MapBlock, 0, 9)

	// 遍历周围的9个格子（包括自己）
	for y := gridY - 1; y <= gridY+1; y++ {
		if y < 0 || y >= aoi.cntsY {
			continue
		}

		for x := gridX - 1; x <= gridX+1; x++ {
			if x < 0 || x >= aoi.cntsX {
				continue
			}

			surroundID := y*aoi.cntsX + x
			if grid, ok := aoi.grids.Get(surroundID); ok {
				surroundGrids = append(surroundGrids, grid)
			}
		}
	}

	return surroundGrids
}

// notifyViewChange 处理视野变化通知
func (aoi *AOIManager) notifyViewChange(entity Entity, otherEntity Entity, isEnter bool) {
	if entity.GetID() == otherEntity.GetID() {
		return // 不处理自己
	}

	// 确保至少一方是观察者才进行视野通知
	viewer1, isViewer1 := otherEntity.(ViewerEntity)
	viewer2, isViewer2 := entity.(ViewerEntity)

	if !isViewer1 && !isViewer2 {
		return // 没有观察者，无需通知
	}

	// 优化：只有观察者才会收到视野更新通知
	if isViewer1 {
		if aoi.useAsync {
			aoi.wg.Add(1)
			go func(v ViewerEntity, e Entity, enter bool) {
				defer aoi.wg.Done()
				if enter {
					v.OnEnterView(e)
				} else {
					v.OnLeaveView(e)
				}
			}(viewer1, entity, isEnter)
		} else {
			if isEnter {
				viewer1.OnEnterView(entity)
			} else {
				viewer1.OnLeaveView(entity)
			}
		}
	}

	if isViewer2 {
		if aoi.useAsync {
			aoi.wg.Add(1)
			go func(v ViewerEntity, e Entity, enter bool) {
				defer aoi.wg.Done()
				if enter {
					v.OnEnterView(e)
				} else {
					v.OnLeaveView(e)
				}
			}(viewer2, otherEntity, isEnter)
		} else {
			if isEnter {
				viewer2.OnEnterView(otherEntity)
			} else {
				viewer2.OnLeaveView(otherEntity)
			}
		}
	}
}

// WaitViewNotify 等待所有视野通知完成
func (aoi *AOIManager) WaitViewNotify() {
	aoi.wg.Wait()
}

// AddEntity 添加实体到AOI管理器
func (aoi *AOIManager) AddEntity(entity Entity) error {
	if entity == nil {
		return fmt.Errorf("实体不能为空")
	}

	// 获取实体位置
	point := entity.GetPosition()
	gID := aoi.GetGIDByPos(point)
	if gID == -1 {
		return fmt.Errorf("实体位置 (%d,%d) 超出地图范围", point.X, point.Y)
	}

	// 获取格子
	grid, ok := aoi.grids.Get(gID)
	if !ok {
		return fmt.Errorf("格子 %d 不存在", gID)
	}

	// 检查实体是否已存在
	if _, exists := aoi.entityGrids.Get(entity.GetID()); exists {
		return fmt.Errorf("实体 %d 已存在", entity.GetID())
	}

	// 添加实体到格子
	grid.Entities.Set(entity.GetID(), entity)
	
	aoi.entityGrids.Set(entity.GetID(), gID)

	// 获取周围格子中的实体，通知视野变化
	surroundGrids := aoi.GetSurroundGridsByGID(gID)
	
	for _, sGrid := range surroundGrids {
		sGrid.Entities.Range(func(id uint32, otherEntity Entity) bool {
			aoi.notifyViewChange(entity, otherEntity, true)
			return true
		})
	}

	if aoi.useAsync {
		aoi.WaitViewNotify() // 等待所有视野通知完成
	}

	return nil
}

// RemoveEntity 从AOI管理器中移除实体
func (aoi *AOIManager) RemoveEntity(entity Entity) error {
	if entity == nil {
		return fmt.Errorf("实体不能为空")
	}

	entityID := entity.GetID()

	// 获取实体所在的格子ID
	gID, ok := aoi.entityGrids.Get(entityID)
	if !ok {
		return fmt.Errorf("实体 %d 不存在于AOI中", entityID)
	}

	// 获取格子
	grid, ok := aoi.grids.Get(gID)
	if !ok {
		return fmt.Errorf("格子 %d 不存在", gID)
	}

	// 通知周围实体
	surroundGrids := aoi.GetSurroundGridsByGID(gID)
	for _, sGrid := range surroundGrids {
		sGrid.Entities.Range(func(id uint32, otherEntity Entity) bool {
			aoi.notifyViewChange(entity, otherEntity, false)
			return true
		})
	}

	// 从格子和映射中移除
	grid.Entities.Del(entityID)
	aoi.entityGrids.Del(entityID)

	if aoi.useAsync {
		aoi.WaitViewNotify() // 等待所有视野通知完成
	}

	return nil
}

// UpdateEntity 更新实体位置
func (aoi *AOIManager) UpdateEntity(entity Entity) error {
	if entity == nil {
		return fmt.Errorf("实体不能为空")
	}

	// 获取实体位置
	point := entity.GetPosition()
	newGID := aoi.GetGIDByPos(point)
	if newGID == -1 {
		return fmt.Errorf("实体位置 (%d,%d) 超出地图范围", point.X, point.Y)
	}

	entityID := entity.GetID()

	// 获取实体当前所在的格子ID
	oldGID, ok := aoi.entityGrids.Get(entityID)
	if !ok {
		return fmt.Errorf("实体 %d 不存在于AOI中", entityID)
	}

	// 如果格子没变，不需要更新
	if oldGID == newGID {
		return nil
	}

	// 获取旧格子
	oldGrid, ok := aoi.grids.Get(oldGID)
	if !ok {
		return fmt.Errorf("旧格子 %d 不存在", oldGID)
	}

	// 获取新格子
	newGrid, ok := aoi.grids.Get(newGID)
	if !ok {
		return fmt.Errorf("新格子 %d 不存在", newGID)
	}

	// 获取旧的周围格子
	oldSurroundGrids := aoi.GetSurroundGridsByGID(oldGID)
	oldSurroundMap := make(map[int32]struct{}, len(oldSurroundGrids))
	for _, grid := range oldSurroundGrids {
		oldSurroundMap[grid.ID] = struct{}{}
	}

	// 获取新的周围格子
	newSurroundGrids := aoi.GetSurroundGridsByGID(newGID)
	newSurroundMap := make(map[int32]struct{}, len(newSurroundGrids))
	for _, grid := range newSurroundGrids {
		newSurroundMap[grid.ID] = struct{}{}
	}

	// 从旧格子中移除实体
	oldGrid.Entities.Del(entityID)

	// 添加到新格子
	newGrid.Entities.Set(entityID, entity)
	aoi.entityGrids.Set(entityID, newGID)

	// 处理视野变化：原来在视野内现在不在视野内的实体
	for _, grid := range oldSurroundGrids {
		if _, exists := newSurroundMap[grid.ID]; !exists {
			grid.Entities.Range(func(id uint32, otherEntity Entity) bool {
				aoi.notifyViewChange(entity, otherEntity, false)
				return true
			})
		}
	}

	// 处理视野变化：原来不在视野内现在在视野内的实体
	for _, grid := range newSurroundGrids {
		if _, exists := oldSurroundMap[grid.ID]; !exists {
			grid.Entities.Range(func(id uint32, otherEntity Entity) bool {
				aoi.notifyViewChange(entity, otherEntity, true)
				return true
			})
		}
	}

	if aoi.useAsync {
		aoi.WaitViewNotify() // 等待所有视野通知完成
	}

	return nil
}

// GetEntitiesInRange 获取指定范围内的实体
func (aoi *AOIManager) GetEntitiesInRange(point types.Point, viewRange int32) []Entity {
	// 确定中心点所在的格子
	centerGID := aoi.GetGIDByPos(point)
	if centerGID == -1 {
		return nil
	}

	// 如果未指定视野范围，使用默认值
	if viewRange <= 0 {
		viewRange = aoi.viewRange
	}

	// 计算实际需要检查的格子范围（优化）
	// 根据视野范围计算需要检查的格子数量
	gridRange := int32(math.Ceil(float64(viewRange) / math.Max(float64(aoi.gridWidth), float64(aoi.gridHeight))))

	// 获取中心格子的坐标
	centerX := centerGID % aoi.cntsX
	centerY := centerGID / aoi.cntsX

	// 预估实体数量
	result := make([]Entity, 0, (gridRange*2+1)*(gridRange*2+1)*4)

	// 遍历周围的格子，查找在视野范围内的实体
	for dy := -gridRange; dy <= gridRange; dy++ {
		gridY := centerY + dy
		if gridY < 0 || gridY >= aoi.cntsY {
			continue
		}

		for dx := -gridRange; dx <= gridRange; dx++ {
			gridX := centerX + dx
			if gridX < 0 || gridX >= aoi.cntsX {
				continue
			}

			gID := gridY*aoi.cntsX + gridX
			grid, ok := aoi.grids.Get(gID)
			if !ok {
				continue
			}

			grid.Entities.Range(func(id uint32, entity Entity) bool {
				// 获取实体位置
				point := entity.GetPosition()

				// 计算与中心点的距离
				distSq := (point.X-point.X)*(point.X-point.X) + (point.Y-point.Y)*(point.Y-point.Y)

				// 使用平方比较避免开方操作
				if distSq <= viewRange*viewRange {
					result = append(result, entity)
				}
				return true
			})
		}
	}

	return result
}

// GetEntitiesByType 获取指定类型的实体
func (aoi *AOIManager) GetEntitiesByType(point types.Point, entityType EntityType) []Entity {
	// 确定中心点所在的格子
	centerGID := aoi.GetGIDByPos(point)
	if centerGID == -1 {
		return nil
	}

	// 获取周围的格子
	surroundGrids := aoi.GetSurroundGridsByGID(centerGID)

	// 预估实体数量
	result := make([]Entity, 0, len(surroundGrids)*2)

	// 遍历周围的格子，查找指定类型的实体
	for _, grid := range surroundGrids {
		grid.Entities.Range(func(id uint32, entity Entity) bool {
			if entity.GetType() == entityType {
				result = append(result, entity)
			}
			return true
		})
	}

	return result
}

// GetEntity 根据ID获取实体
func (aoi *AOIManager) GetEntity(entityID uint32) (Entity, bool) {
	// 获取实体所在的格子ID
	gID, ok := aoi.entityGrids.Get(entityID)
	if !ok {
		return nil, false
	}

	// 获取格子
	grid, ok := aoi.grids.Get(gID)
	if !ok {
		return nil, false
	}

	// 从格子中获取实体
	entity, ok := grid.Entities.Get(entityID)
	return entity, ok
}

// NotifyArea 通用的区域通知方法
func (aoi *AOIManager) NotifyArea(entity Entity, handler NotifyHandler) error {
	entityID := entity.GetID()

	// 获取实体所在格子
	gID, ok := aoi.entityGrids.Get(entityID)
	if !ok {
		return fmt.Errorf("实体 %d 不存在于AOI中", entityID)
	}

	// 获取周围格子
	surroundGrids := aoi.GetSurroundGridsByGID(gID)

	// 通知视野内的所有ViewerEntity
	for _, grid := range surroundGrids {
		grid.Entities.Range(func(id uint32, otherEntity Entity) bool {
			// 包括自己
			// if id == entityID {
			// 	return true
			// }

			// 判断是否为ViewerEntity
			if viewer, ok := otherEntity.(ViewerEntity); ok {
				if aoi.useAsync {
					aoi.wg.Add(1)
					go func() {
						defer aoi.wg.Done()
						handler(viewer)
					}()
				} else {
					handler(viewer)
				}
			}
			return true
		})
	}

	if aoi.useAsync {
		aoi.WaitViewNotify()
	}

	return nil
}

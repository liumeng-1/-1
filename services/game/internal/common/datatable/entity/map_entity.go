//===================================================
//创建时间：2025-04-09 05:17:20
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// MapEntity 数据表实体
type MapEntity struct {
	// 编号
	ID int32
	// 名称
	Name string
	// 宽度
	Width int32
	// 高度
	Height int32
	// 地图类型(1主城 2野外 3副本 4帮派 5迷宫等)
	Type int32
	// 能否组队
	IsTeam bool
}

// GetID 获取实体ID
func (e *MapEntity) GetID() int32 {
	return e.ID
}


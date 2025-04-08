//===================================================
//创建时间：2025-04-08 07:55:33
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// MapEffectEntity 数据表实体
type MapEffectEntity struct {
	// 编号
	ID int32
	// 地图id
	MapID int32
	// 坐标
	X int32
	// 坐标
	Y int32
	// 文件路径
	Path string
	// 备注
	Des string
}

// GetID 获取实体ID
func (e *MapEffectEntity) GetID() int32 {
	return e.ID
}


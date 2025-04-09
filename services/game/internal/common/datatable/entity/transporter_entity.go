//===================================================
//创建时间：2025-04-09 05:17:20
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// TransporterEntity 数据表实体
type TransporterEntity struct {
	// 刷新点ID
	ID int32
	// 地图ID
	MapID int32
	// 备注
	PosX int32
	// 备注
	PosY int32
	// 传送点名称
	Name string
	// 目标地图ID
	TargetMapID int32
	// 目标X坐标
	TargetX int32
	// 目标Y坐标
	TargetY int32
}

// GetID 获取实体ID
func (e *TransporterEntity) GetID() int32 {
	return e.ID
}


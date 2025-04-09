//===================================================
//创建时间：2025-04-09 05:17:20
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// ModelEntity 数据表实体
type ModelEntity struct {
	// ID
	ID int32
	// 名称
	Name string
	// 是否有战斗模型
	IsCombatModel bool
	// 已经做好的染色
	Color bool
	// 是否有头像
	Portraits bool
}

// GetID 获取实体ID
func (e *ModelEntity) GetID() int32 {
	return e.ID
}


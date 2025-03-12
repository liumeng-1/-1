//===================================================
//创建时间：2025-03-12 09:14:20
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// ModelEntity 数据表实体
type ModelEntity struct {
	// ID
	ID int32
	// 名称
	Name string
	// 静立
	Stand string
	// 行走
	Walk string
}

// GetID 获取实体ID
func (e *ModelEntity) GetID() int32 {
	return e.ID
}


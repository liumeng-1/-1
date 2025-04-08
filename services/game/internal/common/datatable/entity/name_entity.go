//===================================================
//创建时间：2025-04-08 07:55:33
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// NameEntity 数据表实体
type NameEntity struct {
	// 编号
	ID int32
	// 姓
	Family string
	// 名
	Name string
}

// GetID 获取实体ID
func (e *NameEntity) GetID() int32 {
	return e.ID
}


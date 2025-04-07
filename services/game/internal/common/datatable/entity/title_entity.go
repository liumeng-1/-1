//===================================================
//创建时间：2025-04-07 10:54:36
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// TitleEntity 数据表实体
type TitleEntity struct {
	// id
	ID int32
	// 称谓
	Name string
	// 显示介绍
	Desc string
	// 是否可以删除
	Deletable bool
	// 有效期(0表示永久)
	ValidTime int32
	// 0代表无加成
	AttrType uint8
	// 加成的数值
	AttrValue uint32
}

// GetID 获取实体ID
func (e *TitleEntity) GetID() int32 {
	return e.ID
}


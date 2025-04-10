//===================================================
//创建时间：2025-04-10 05:29:26
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// ItemEntity 数据表实体
type ItemEntity struct {
	// ID
	ID int32
	// 名称
	Name string
	// 大模型
	Icon string
	// 总类
	MainType int32
	// 子类
	SubType int32
	// 参数
	Value int32
	// 描述
	Description string
	// 叠加
	IsAdd bool
	// 价格
	Price int32
	// 备忘
	Remark string
}

// GetID 获取实体ID
func (e *ItemEntity) GetID() int32 {
	return e.ID
}


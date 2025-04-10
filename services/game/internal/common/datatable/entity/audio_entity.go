//===================================================
//创建时间：2025-04-10 05:29:26
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// AudioEntity 数据表实体
type AudioEntity struct {
	// 编号
	ID int32
	// 描述
	Desc string
	// 路径
	AssetPath string
}

// GetID 获取实体ID
func (e *AudioEntity) GetID() int32 {
	return e.ID
}


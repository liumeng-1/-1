//===================================================
//创建时间：2025-03-12 09:14:20
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// DansEntity 数据表实体
type DansEntity struct {
	// Id
	ID int32
	// 名称
	Name string
	// 主页描述
	Des string
	// 游戏内道具描述
	Des1 string
	// 基础效果
	Des2 string
	// 图标
	Icon string
}

// GetID 获取实体ID
func (e *DansEntity) GetID() int32 {
	return e.ID
}


//===================================================
//创建时间：2025-04-07 10:54:36
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// UIFormEntity 数据表实体
type UIFormEntity struct {
	// 编号
	ID int32
	// 描述
	Desc string
	// 名称
	Name string
	// UI分组编号
	UIGroupId int32
	// 禁用层级管理
	DisableUILayer bool
	// 是否锁定
	IsLock bool
	// 路径
	AssetPath string
	// 允许多实例
	CanMulit bool
	// 显示类型0=普通1=反切
	ShowMode int32
	// 特效
	Effects int32
	// 移动
	IsMove bool
}

// GetID 获取实体ID
func (e *UIFormEntity) GetID() int32 {
	return e.ID
}


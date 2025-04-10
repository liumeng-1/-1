//===================================================
//创建时间：2025-04-10 05:29:26
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// SkillPetEntity 数据表实体
type SkillPetEntity struct {
	// id
	ID int32
	// 称谓
	Name string
	// 0被动1主动2战斗主动
	Type int32
	// 显示介绍
	Des string
	// 图标
	Icon string
	// 消耗介绍
	Des1 string
}

// GetID 获取实体ID
func (e *SkillPetEntity) GetID() int32 {
	return e.ID
}


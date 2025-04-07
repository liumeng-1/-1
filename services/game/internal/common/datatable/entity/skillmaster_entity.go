//===================================================
//创建时间：2025-04-07 10:54:36
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// SkillMasterEntity 数据表实体
type SkillMasterEntity struct {
	// id
	ID int32
	// 名称
	Name string
	// 显示介绍
	Des string
	// 图标
	Icon string
	// 门派ID
	SchoolId uint8
	// 门派
	School string
	// 0无7命中6伤害8灵力10躲避13防御9速度12气血11魔法15法术防御
	AttrType uint8
	// 加成倍率
	Multiplier float32
}

// GetID 获取实体ID
func (e *SkillMasterEntity) GetID() int32 {
	return e.ID
}


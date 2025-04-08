//===================================================
//创建时间：2025-04-08 07:55:33
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// SkillContainsEntity 数据表实体
type SkillContainsEntity struct {
	// id
	ID int32
	// 主技能ID
	MasterId int32
	// 名称
	Name string
	// 简介
	Des string
	// 使用条件
	Des1 string
	// 消耗
	Des2 string
	// 图标
	Icon string
	// 需要飞升
	NeedFly bool
	// 需要化圣
	NeedHoly bool
	// 学习等级
	LearnLevel uint32
}

// GetID 获取实体ID
func (e *SkillContainsEntity) GetID() int32 {
	return e.ID
}


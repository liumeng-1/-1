//===================================================
//创建时间：2025-04-10 05:29:26
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// PetEntity 数据表实体
type PetEntity struct {
	// ID
	ID int32
	// 名称
	Name string
	// 参战等级
	FightingLevel int32
	// 攻击资质
	Attack int32
	// 防御资质
	Defense int32
	// 体力资质
	Health int32
	// 法力资质
	Magic int32
	// 速度资质
	Speed int32
	// 躲闪资质
	Dodge int32
	// 最小成长
	GrowthRateMin float32
	// 最大成长
	GrowthRateMax float32
	// 变异方案A
	ColorA int32
	// 变异方案B
	ColorB int32
	// 技能
	Skills string
}

// GetID 获取实体ID
func (e *PetEntity) GetID() int32 {
	return e.ID
}


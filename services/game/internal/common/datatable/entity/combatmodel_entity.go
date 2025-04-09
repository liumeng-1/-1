//===================================================
//创建时间：2025-04-09 05:17:20
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// CombatModelEntity 数据表实体
type CombatModelEntity struct {
	// ID
	ID int32
	// 名称
	Name string
	// 攻击
	Attack string
	// 攻击1
	Attack1 string
	// 死亡
	Death string
	// 防御
	Defense string
	// 待战
	Fight string
	// 施法
	Magic string
	// 跑去
	Run string
	// 挨打
	Thrashing string
}

// GetID 获取实体ID
func (e *CombatModelEntity) GetID() int32 {
	return e.ID
}


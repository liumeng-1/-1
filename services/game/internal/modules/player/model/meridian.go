package model

type Meridian struct {
	//剩余乾元丹
	RemainingQianYuanDan int32 `bson:"remaining_qian_yuan_dan"`
	//乾元丹
	QianYuanDan int32 `bson:"qian_yuan_dan"`
	//可换乾元丹
	CanChangeQianYuanDan int32 `bson:"can_change_qian_yuan_dan"`
	//附加乾元丹
	AdditionalQianYuanDan int32 `bson:"additional_qian_yuan_dan"`
	//技能树
	SkillTree []int32 `bson:"skill_tree"`
}

// NewMeridian 创建奇经八脉
func NewMeridian() *Meridian {
	return &Meridian{
		RemainingQianYuanDan: 0,
		QianYuanDan:         0,
		CanChangeQianYuanDan: 0,
		AdditionalQianYuanDan: 0,
		SkillTree:            []int32{1, 2, 3},
	}
}

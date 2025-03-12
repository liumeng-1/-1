package model



// 统一技能接口
type Skill interface {
	GetID() int32
	GetLevel() int32
	Upgrade()
}

// 基础技能结构
type BaseSkill struct {
	ID    int32  `bson:"id"`
	Level uint32 `bson:"level"`
}

// 主技能结构
type MainSkill struct {
	BaseSkill
	SubSkills []SubSkill `bson:"sub_skills"`
}

// 实现统一接口
func (s *BaseSkill) GetID() int32     { return s.ID }
func (s *BaseSkill) GetLevel() uint32 { return s.Level }
func (s *BaseSkill) Upgrade()         { s.Level++ }

// 子技能结构保持原有定义
type SubSkill struct {
	BaseSkill
	Learned bool `bson:"learned"`
}

// 快捷技能结构
type Shortcut struct {
	Position int32 `bson:"position"`
	SkillID  int32 `bson:"skill_id"`
}

// 玩家技能系统
type PlayerSkills struct {
	// 师门技能
	SchoolSkills []MainSkill `bson:"school_skills"`
	// 生活技能
	LifeSkills []BaseSkill `bson:"life_skills"`
	// 剧情技能
	QuestSkills []BaseSkill `bson:"quest_skills"`
	// 其他技能
	OtherSkills []BaseSkill `bson:"other_skills"`
	// 快捷技能
	Shortcuts map[int32]Shortcut `bson:"shortcuts"`
}

func NewPlayerSkills() *PlayerSkills {
	return &PlayerSkills{
		SchoolSkills: make([]MainSkill, 0),
		LifeSkills:   make([]BaseSkill, 0),
		QuestSkills:  make([]BaseSkill, 0),
		OtherSkills:  make([]BaseSkill, 0),
		Shortcuts:    make(map[int32]Shortcut),
	}
}

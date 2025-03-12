package module

import (
	"fmt"
	"server/services/game/internal/common/datatable/table"

	"server/services/game/internal/modules/player/model"

	"go.mongodb.org/mongo-driver/bson"
)

var _ SkillModule = (*skillModule)(nil)

type SkillModule interface {
	// 升级生活技能
	UpgradeLifeSkill(skillID int32) error
	// 升级剧情技能
	UpgradeQuestSkill(skillID int32) error
	// 升级其他技能
	UpgradeOtherSkill(skillID int32) error
	// 设置技能快捷键
	SetShortcut(position int32, skillID int32) error
	// 移除技能快捷键
	RemoveShortcut(position int32) error
}
type SkillType uint8

// 定义技能类型常量
const (
	// 师门技能
	SkillTypeSchool SkillType = 1
	// 生活技能
	SkillTypeLife SkillType = 2
	// 任务技能
	SkillTypeQuest SkillType = 3
	// 其他技能
	SkillTypeOther SkillType = 4
)

type skillModule struct {
	*model.Player
	notify NotifyModule
	update UpdeteFunc
}

// NewSkillService 创建技能服务
func NewSkillModule(player *model.Player, notify NotifyModule, update UpdeteFunc) SkillModule {
	return &skillModule{
		Player: player,
		notify: notify,
		update: update,
	}
}

// 查找技能
func (s *skillModule) findSkill(skillID int32) *model.BaseSkill {
	for _, skill := range s.Skill.LifeSkills {
		if skill.ID == skillID {
			return &skill
		}
	}
	for _, skill := range s.Skill.QuestSkills {
		if skill.ID == skillID {
			return &skill
		}
	}
	for _, skill := range s.Skill.OtherSkills {
		if skill.ID == skillID {
			return &skill
		}
	}
	return nil
}

// UpgradeSkill 升级技能
func (s *skillModule) upgradeSkill(skillID int32, skillType SkillType) {
	// 检查技能是否存在
	skill := s.findSkill(skillID)

	if skill == nil {
		switch skillType {
		case SkillTypeLife:
			s.Skill.LifeSkills = append(s.Skill.LifeSkills, model.BaseSkill{
				ID:    skillID,
				Level: 1,
			})
		case SkillTypeQuest:
			s.Skill.QuestSkills = append(s.Skill.QuestSkills, model.BaseSkill{
				ID:    skillID,
				Level: 1,
			})
		case SkillTypeOther:
			s.Skill.OtherSkills = append(s.Skill.OtherSkills, model.BaseSkill{
				ID:    skillID,
				Level: 1,
			})
		default:
			return
		}
	} else {
		skill.Upgrade()
	}
}

// UpgradeLifeSkill 升级生活技能
func (s *skillModule) UpgradeLifeSkill(skillID int32) error {
	s.Lock()
	defer s.Unlock()
	// 检查技能是否存在
	if table.Skill.GetByID(skillID) == nil {
		return fmt.Errorf("技能不存在")
	}
	s.upgradeSkill(skillID, SkillTypeLife)
	s.update(bson.M{"skill.life_skills": s.Skill.LifeSkills})
	s.Calculate()
	s.notify.NotifyAttrChange()
	s.notify.NotifyOtherSkillChange(SkillTypeLife)
	return nil
}

// UpgradeQuestSkill 升级剧情技能
func (s *skillModule) UpgradeQuestSkill(skillID int32) error {
	s.Lock()
	defer s.Unlock()
	// 检查技能是否存在
	if table.Skill.GetByID(skillID) == nil {
		return fmt.Errorf("技能不存在")
	}
	s.upgradeSkill(skillID, SkillTypeQuest)
	s.update(bson.M{"skill.quest_skills": s.Skill.QuestSkills})
	s.notify.NotifyOtherSkillChange(SkillTypeQuest)
	return nil
}

// UpgradeOtherSkill 升级其他技能
func (s *skillModule) UpgradeOtherSkill(skillID int32) error {
	s.Lock()
	defer s.Unlock()
	// 检查技能是否存在
	if table.Skill.GetByID(skillID) == nil {
		return fmt.Errorf("技能不存在")
	}
	s.upgradeSkill(skillID, SkillTypeOther)
	s.update(bson.M{"skill.other_skills": s.Skill.OtherSkills})
	s.Calculate()
	s.notify.NotifyAttrChange()
	s.notify.NotifyOtherSkillChange(SkillTypeOther)
	return nil
}

// SetShortcut 设置技能快捷键
func (s *skillModule) SetShortcut(position int32, skillID int32) error {
	s.Lock()
	defer s.Unlock()
	// 检查位置是否合法
	if position < 1 || position > 8 {
		return fmt.Errorf("快捷键位置不合法")
	}
	// 检查技能是否存在
	if s.findSkill(skillID) == nil {
		return fmt.Errorf("技能不存在")
	}
	// 设置快捷技能
	s.Skill.Shortcuts[position] = model.Shortcut{Position: position, SkillID: skillID}
	s.update(bson.M{"skill.shortcuts": s.Skill.Shortcuts})
	s.notify.NotifyShortcutChange()
	return nil
}

// RemoveShortcut 移除技能快捷键
func (s *skillModule) RemoveShortcut(position int32) error {
	s.Lock()
	defer s.Unlock()
	delete(s.Skill.Shortcuts, position)
	s.update(bson.M{"skill.shortcuts": s.Skill.Shortcuts})
	s.notify.NotifyShortcutChange()
	return nil
}

// GetShortcut 获取技能快捷键
func (s *skillModule) GetShortcut(position int32) *model.BaseSkill {
	s.RLock()
	defer s.RUnlock()
	shortcut, ok := s.Skill.Shortcuts[position]
	if !ok {
		return nil
	}
	return s.findSkill(shortcut.SkillID)
}

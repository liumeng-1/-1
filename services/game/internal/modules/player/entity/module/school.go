package module

import (
	"fmt"
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/common/datatable/table"
	"server/services/game/internal/modules/player/config"

	"server/services/game/internal/modules/player/model"

	"go.mongodb.org/mongo-driver/bson"
)

var _ SchoolModule = (*schoolModule)(nil)

type SchoolModule interface {
	// 升级师门技能
	UpgradeSchoolSkill(skillID int32) error
	// 加入门派
	JoinSchool(schoolID model.SchoolType) error
	// 退出门派
	ExitSchool() error
}

type schoolModule struct {
	*model.Player
	notify NotifyModule
	config *config.Config
	update UpdeteFunc
}

// NewSchoolModule 创建师门模块
func NewSchoolModule(player *model.Player, notify NotifyModule, update UpdeteFunc, config *config.Config) SchoolModule {
	return &schoolModule{
		Player: player,
		notify: notify,
		config: config,
		update: update,
	}
}

// 加入门派
func (s *schoolModule) JoinSchool(schoolID model.SchoolType) error {
	s.Lock()
	defer s.Unlock()
	// 检查是否已经加入门派
	if s.BaseInfo.School != 0 {
		return fmt.Errorf("您已经加入过门派了，无法再加入另一个门派")
	}

	// 检查等级要求
	if s.BaseInfo.Level < s.config.JoinLevelReq {
		return fmt.Errorf("等级达到%d级后才可进入门派", s.config.JoinLevelReq)
	}
	var newSkills []model.MainSkill
	// 预处理:构建子技能映射表,key为主技能ID
	subSkillMap := make(map[int32][]*entity.SkillContainsEntity)
	subSkillList := table.SkillContains.GetList()
	for _, e := range subSkillList {
		if e == nil {
			continue
		}
		subSkillMap[e.MasterId] = append(subSkillMap[e.MasterId], e)
	}

	// 遍历所有主技能，找出属于该门派的技能
	skillList := table.SkillMaster.GetList()
	for _, skill := range skillList {
		if skill == nil {
			continue
		}

		// 检查是否是该门派的技能
		if skill.SchoolId != uint8(schoolID) {
			continue
		}

		// 创建主技能，初始1级
		mainSkill := model.MainSkill{
			BaseSkill: model.BaseSkill{
				ID:    skill.ID,
				Level: 1,
			},
			SubSkills: make([]model.SubSkill, 0),
		}

		// 直接从映射表获取子技能列表
		if subSkills, ok := subSkillMap[skill.ID]; ok {
			for _, subSkill := range subSkills {
				// 检查是否1级就可以学会
				mainSkill.SubSkills = append(mainSkill.SubSkills, model.SubSkill{
					BaseSkill: model.BaseSkill{
						ID:    subSkill.ID,
						Level: 1,
					},
					Learned: subSkill.LearnLevel <= 1,
				})
			}
		}
		// 添加到新技能列表
		newSkills = append(newSkills, mainSkill)
	}
	// 2. 更新数据并重新计算属性
	s.Skill.SchoolSkills = newSkills
	s.update(bson.M{"skill.school_skills": s.Skill.SchoolSkills})
	// 广播门派消息
	//TODO s.notify.SchoolBroadcast(schoolID, fmt.Sprintf("恭喜%s加入门派", s.Name))
	s.notify.Tip(fmt.Sprintf("您已经成为#G/%s#Y/弟子", model.SchoolName[schoolID]))
	s.notify.NotifyBaseInfoChange()
	return nil
}

// 退出门派
func (s *schoolModule) ExitSchool() error {
	s.Lock()
	defer s.Unlock()
	// 检查是否已经加入门派
	if s.BaseInfo.School == 0 {
		return fmt.Errorf("您还没有加入门派，无法退出")
	}
	// 保存门派信息 由清空师门技能保存
	s.BaseInfo.School = 0
	// 清空师门技能
	s.Skill.SchoolSkills = make([]model.MainSkill, 0)
	s.update(bson.M{
		"$unset": bson.M{
			"skill.school_skills": "",
		},
	})
	// 广播门派消息
	s.Calculate()
	s.notify.NotifyAttrChange()
	//TODO s.notify.SchoolBroadcast(0, fmt.Sprintf("%s离开了门派", s.Name))
	s.notify.Tip("您已经离开了门派")
	s.notify.NotifyBaseInfoChange()
	return nil
}

// UpgradeSchoolSkill 升级师门技能
func (s *schoolModule) UpgradeSchoolSkill(skillID int32) error {
	// 查找并升级主技能
	for i, skill := range s.Skill.SchoolSkills {
		if skill.ID == skillID {
			// 升级主技能
			s.Skill.SchoolSkills[i].Level++

			// 同步升级子技能
			for j := range s.Skill.SchoolSkills[i].SubSkills {
				// 子技能等级跟随主技能
				s.Skill.SchoolSkills[i].SubSkills[j].Level = s.Skill.SchoolSkills[i].Level
				// 检查是否达到学习条件
				subSkillInfo := table.SkillContains.GetByID(s.Skill.SchoolSkills[i].SubSkills[j].ID)
				if subSkillInfo != nil {
					if s.Skill.SchoolSkills[i].Level >= subSkillInfo.LearnLevel {
						// 检查飞升和化圣条件
						if (!subSkillInfo.NeedFly || s.Boundary >= model.BoundaryAscending) && (!subSkillInfo.NeedHoly || s.Boundary >= model.BoundaryHuaSheng) {
							// 如果之前未学会,现在学会了,发送通知
							if !s.Skill.SchoolSkills[i].SubSkills[j].Learned {
								s.Skill.SchoolSkills[i].SubSkills[j].Learned = true
								// 发送学会技能通知
								s.notify.Tip(fmt.Sprintf("恭喜你学会了%s", subSkillInfo.Name))
							}
						}
					}
				}
			}

			return nil
		}
	}
	s.update(bson.M{"skill.school_skills": s.Skill.SchoolSkills})
	s.Calculate()
	s.notify.NotifyAttrChange()
	s.notify.NotifySchoolSkillChange()
	return nil

}

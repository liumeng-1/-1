package module

import (
	"gale/utils/eventbus"
	"server/services/game/internal/common/types"
	"server/services/game/internal/modules/player/model"
	worldModel "server/services/game/internal/modules/world/model"
	"server/services/game/internal/pb"

	"go.mongodb.org/mongo-driver/bson"
	"google.golang.org/protobuf/proto"
)

type (
	UpdeteFunc  func(update bson.M)
	SendMsgFunc func(msgID uint32, msg proto.Message)
)
type notifyModule struct {
	*model.Player
	sendMsg  SendMsgFunc
	eventbus eventbus.Bus
}

// NotifyService 通知服务接口
type NotifyModule interface {

	//提示消息
	Tip(msg string)
	
	
	
	//通知称谓列表变化
	NotifyTitleListChange()
	//通知称谓特效变化
	NotifyTitleEffectChange()
	// NotifyAttrChange 通知属性变化
	NotifyAttrChange()
	//基础信息变更
	NotifyBaseInfoChange()
	//  通知显示信息
	NotifyDisplayInfo()
	// 通知师门技能变化
	NotifySchoolSkillChange()
	//通知其他类型变化
	NotifyOtherSkillChange(skillType SkillType)
	//通知快捷技能变化
	NotifyShortcutChange()
	// 通知修炼信息
	NotifyCultivationInfo()
	//通知地图周围的玩家
	NotifyMapSendChat(msg string)
	//通知地图播放特效
	NotifyMapPlayEffect(effectType model.EffectType)
}

// NewNotifyModule 创建通知服务
func NewNotifyModule(player *model.Player, sendMsg SendMsgFunc, eventbus eventbus.Bus) NotifyModule {
	return &notifyModule{
		Player:   player,
		sendMsg:  sendMsg,
		eventbus: eventbus,
	}
}



func (s *notifyModule) Tip(msg string) {
	s.sendMsg(uint32(pb.MsgID_MSG_TipResponse), &pb.TipResponse{
		Message: msg,
	})
}

// NotifyDisplayInfo 通知显示信息变化
func (s *notifyModule) NotifyDisplayInfo() {

	// 通知周围玩家
	s.eventbus.Publish("world.NotifyArea", s.Map.MapID, s, func(viewer worldModel.ViewerEntity) {
		//TODO 	发给客户端周围玩家需要更新的信息
	})
}

// NotifyTitleEffectChange 通知称谓特效变化
func (s *notifyModule) NotifyTitleEffectChange() {
	// 构造特效更新消息
	effectMsg := &pb.TitleEffectResponse{
		Effects: make([]*pb.TitleEffect, 0, len(s.Display.Effects)),
	}

	// 添加特效列表
	for _, effect := range s.Display.Effects {
		effectMsg.Effects = append(effectMsg.Effects, &pb.TitleEffect{
			Id:         effect.ID,
			CreateTime: effect.CreateTime.Unix(),
		})
	}
	s.sendMsg(uint32(pb.MsgID_MSG_TitleResponse), effectMsg)
}

// NotifyTitleListChange 通知称谓列表变化
func (s *notifyModule) NotifyTitleListChange() {
	// 构造称谓更新消息
	titleMsg := &pb.TitleResponse{
		Titles: make([]int32, 0, len(s.Display.Titles)),
	}
	// 添加称谓列表
	for _, title := range s.Display.Titles {
		titleMsg.Titles = append(titleMsg.Titles, title.ID)
	}
	// 发送消息
	s.sendMsg(uint32(pb.MsgID_MSG_TitleResponse), titleMsg)
}

// NotifyAttrChange 通知属性变化
func (s *notifyModule) NotifyAttrChange() {

	// 构造属性更新消息
	attrMsg := &pb.AttrChangeResponse{
		BaseAttr: &pb.BaseAttr{
			Constitution: s.Attr.BaseAttrs[model.AttrConstitution],
			MagicPower:   s.Attr.BaseAttrs[model.AttrMagicPower],
			Strength:     s.Attr.BaseAttrs[model.AttrStrength],
			Endurance:    s.Attr.BaseAttrs[model.AttrEndurance],
			Agility:      s.Attr.BaseAttrs[model.AttrAgility],
			Potential:    s.Potential,
		},
		BattleAttr: &pb.BattleAttr{
			Damage:     s.Attr.BattleAttrs[model.AttrDamage],
			Accuracy:   s.Attr.BattleAttrs[model.AttrAccuracy],
			Spirit:     s.Attr.BattleAttrs[model.AttrSpirit],
			Speed:      s.Attr.BattleAttrs[model.AttrSpeed],
			Dodge:      s.Attr.BattleAttrs[model.AttrDodge],
			Defense:    s.Attr.BattleAttrs[model.AttrDefense],
			MaxMana:    s.MaxMP,
			Mana:       s.MP,
			MaxHp:      s.MaxHP,
			HpCap:      s.HPCap,
			Hp:         s.HP,
			MaxStamina: s.MaxStamina,
			Stamina:    s.Stamina,
			MaxEnergy:  s.MaxEnergy,
			Energy:     s.Energy,
			MaxRage:    s.MaxRage,
			Rage:       s.Rage,
		},
		SpecialAttr: &pb.SpecialAttr{
			MagicDamage:       s.Attr.BattleAttrs[model.SpecialAttrMagicDamage],
			MagicDefense:      s.Attr.BattleAttrs[model.SpecialAttrMagicDefense],
			Heal:              s.Attr.BattleAttrs[model.SpecialAttrHeal],
			HpRecover:         s.Attr.BattleAttrs[model.SpecialAttrHPRecover],
			FixedDamage:       s.Attr.BattleAttrs[model.SpecialAttrFixedDamage],
			MagicDamageResult: s.Attr.BattleAttrs[model.SpecialAttrMagicDamageResult],
			Block:             s.Attr.BattleAttrs[model.SpecialAttrBlock],
			Critical:          s.Attr.BattleAttrs[model.SpecialAttrCritical],
			Penetrate:         s.Attr.BattleAttrs[model.SpecialAttrPenetrate],
			AntiPhyCritical:   s.Attr.BattleAttrs[model.SpecialAttrAntiPhyCritical],
			MagicCritical:     s.Attr.BattleAttrs[model.SpecialAttrMagicCritical],
			SealHit:           s.Attr.BattleAttrs[model.SpecialAttrSealHit],
			PhyCritical:       s.Attr.BattleAttrs[model.SpecialAttrPhyCritical],
			AntiMagCritical:   s.Attr.BattleAttrs[model.SpecialAttrAntiMagCritical],
			AntiSeal:          s.Attr.BattleAttrs[model.SpecialAttrAntiSeal],
		},
	}
	// 发送消息
	s.sendMsg(uint32(pb.MsgID_MSG_AttrResponse), attrMsg)
}

// NotifySchoolSkillChange 通知师门技能变化
func (s *notifyModule) NotifySchoolSkillChange() {
	schoolSkillMsg := &pb.SchoolSkillResponse{
		SchoolSkills: make([]*pb.SchoolSkillInfo, 0, len(s.Skill.SchoolSkills)),
	}
	for i, skill := range s.Skill.SchoolSkills {
		schoolSkillMsg.SchoolSkills = append(schoolSkillMsg.SchoolSkills, &pb.SchoolSkillInfo{
			Skill: &pb.SkillInfo{
				Id:    skill.ID,
				Level: skill.Level,
			},
		})
		for _, subSkill := range skill.SubSkills {
			schoolSkillMsg.SchoolSkills[i].SubSkills = append(schoolSkillMsg.SchoolSkills[i].SubSkills, &pb.SubSkillInfo{
				Id:    subSkill.ID,
				Level: subSkill.Level,
			})
		}
	}
	s.sendMsg(uint32(pb.MsgID_MSG_SchoolSkillResponse), schoolSkillMsg)
}

// NotifyOtherSkillChange 通知其他类型技能变化
func (s *notifyModule) NotifyOtherSkillChange(skillType SkillType) {
	// 构造其他技能更新消息
	switch skillType {
	case SkillTypeOther:
		otherSkillMsg := &pb.OtherSkillResponse{
			OtherSkills: make([]*pb.SkillInfo, 0, len(s.Skill.OtherSkills)),
		}
		for _, skill := range s.Skill.OtherSkills {
			otherSkillMsg.OtherSkills = append(otherSkillMsg.OtherSkills, &pb.SkillInfo{
				Id:    skill.ID,
				Level: skill.Level,
			})
		}
		s.sendMsg(uint32(pb.MsgID_MSG_OtherSkillResponse), otherSkillMsg)
	case SkillTypeQuest:
		otherSkillMsg := &pb.QuestSkillResponse{
			QuestSkills: make([]*pb.SkillInfo, 0, len(s.Skill.QuestSkills)),
		}
		for _, skill := range s.Skill.QuestSkills {
			otherSkillMsg.QuestSkills = append(otherSkillMsg.QuestSkills, &pb.SkillInfo{
				Id:    skill.ID,
				Level: skill.Level,
			})
		}
		s.sendMsg(uint32(pb.MsgID_MSG_QuestSkillResponse), otherSkillMsg)
	case SkillTypeLife:
		otherSkillMsg := &pb.LifeSkillResponse{
			LifeSkills: make([]*pb.SkillInfo, 0, len(s.Skill.LifeSkills)),
		}
		for _, skill := range s.Skill.LifeSkills {
			otherSkillMsg.LifeSkills = append(otherSkillMsg.LifeSkills, &pb.SkillInfo{
				Id:    skill.ID,
				Level: skill.Level,
			})
		}
		s.sendMsg(uint32(pb.MsgID_MSG_LifeSkillResponse), otherSkillMsg)
	}

}

// NotifyShortcutChange 通知快捷技能变化
func (s *notifyModule) NotifyShortcutChange() {
	// 构造快捷技能更新消息
	shortcutMsg := &pb.ShortcutResponse{
		Shortcuts: make([]*pb.ShortcutInfo, 0, len(s.Skill.Shortcuts)),
	}
	for _, skill := range s.Skill.Shortcuts {
		shortcutMsg.Shortcuts = append(shortcutMsg.Shortcuts, &pb.ShortcutInfo{
			Position: skill.Position,
			SkillId:  skill.SkillID,
		})
	}
	s.sendMsg(uint32(pb.MsgID_MSG_ShortcutResponse), shortcutMsg)
}

func (s *notifyModule) NotifyBaseInfoChange() {
	s.sendMsg(uint32(pb.MsgID_MSG_BaseInfoChangeResponse), &pb.BaseInfoChangeResponse{
		BaseInfo: &pb.BaseInfo{
			Id:         s.ID,
			Level:      s.Level,
			School:     int32(s.Player.School),
			Sex:        int32(s.Player.Sex),
			Popularity: s.Popularity,
			Race:       int32(s.Player.Race),
			Current:    s.Current,
			Next:       s.Next,
			Boundary:   int32(s.Player.Boundary),
		},
	})
}

func (s *notifyModule) NotifyCultivationInfo() {
	//TODO 通知客户端
}

// 在 mapModule 中使用
// 发送特效
func (s *notifyModule) NotifyMapPlayEffect(effectType model.EffectType) {
	s.eventbus.Publish("world.NotifyArea", s.Map.MapID, s, func(viewer worldModel.ViewerEntity) {
		//TODO 	发给客户端周围玩家需要更新的信息
	})
}

// 发送聊天
func (s *notifyModule) NotifyMapSendChat(msg string) {
	s.eventbus.Publish("world.NotifyArea", s.Map.MapID, s, func(viewer worldModel.ViewerEntity) {
		//TODO 	发给客户端周围玩家需要更新的信息
	})
}

// 移动
func (s *notifyModule) NotifyMove(id uint32, pos types.Point) {

}

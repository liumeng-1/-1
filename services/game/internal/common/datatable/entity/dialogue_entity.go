//===================================================
//创建时间：2025-04-10 05:29:26
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// DialogueEntity 数据表实体
type DialogueEntity struct {
	// 剧情和NPC需要调用他
	ID int32
	// 是否显示NPC头像否则显示玩家头像
	IsNpc bool
	// 备注  |分割
	Des string
	// 1-1000剧情对话1000-2000NPC对话2000-3000回调对话5000怪物对话
	DialogueText string
	// 下次对话的id
	Next int32
	// 结束对话以后发送的数据
	EventID int32
	// 1-1000剧情1000-1500Npc1500-2000怪物2000以后是回调对话id3000以后本地对事件比如窗口打开4000本地商店5000特殊选项
	Options string
}

// GetID 获取实体ID
func (e *DialogueEntity) GetID() int32 {
	return e.ID
}


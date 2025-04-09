//===================================================
//创建时间：2025-04-09 05:17:20
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package entity

// NpcEntity 数据表实体
type NpcEntity struct {
	// NPC ID
	ID int32
	// 地图ID
	Map int32
	// 名称
	Name string
	// 模型
	ModelID int32
	// 对话ID
	DialogueID int32
	// int
	PosX int32
	// int
	PosY int32
	// 朝向
	Direction int32
	// 称谓
	Title string
	// 0普通1商业2特殊3传送4任务
	EventID int32
}

// GetID 获取实体ID
func (e *NpcEntity) GetID() int32 {
	return e.ID
}


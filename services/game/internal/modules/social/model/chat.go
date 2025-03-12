package model

import (
	"server/services/game/internal/pb"
	"time"
)

// ChatType 聊天类型
type ChatType uint8

const (
	ChatTypeWorld   ChatType = iota // 世界聊天
	ChatTypeCurrent                 // 当前聊天
	ChatTypeTeam                    // 队伍聊天
	ChatTypeSchool                  // 门派聊天
	ChatTypeGuild                   // 帮派聊天
	ChatTypeRumor                   // 传闻
)

// Message 消息结构体
type ChatMessage struct {
	SenderID   uint32    // 发送者ID
	SenderName string    // 发送者名称
	Content    string    // 消息内容
	Timestamp  time.Time // 时间戳
	Channel    ChatType  // 所属频道
}

// ToDB 转换为数据库格式
func (c *ChatMessage) ToProto() *pb.SendChatResponse {
	return &pb.SendChatResponse{
		SenderId:   c.SenderID,
		SenderName: c.SenderName,
		Content:    c.Content,
		Time:       c.Timestamp.Unix(),
		ChatType:   pb.ChatType(c.Channel),
	}
}

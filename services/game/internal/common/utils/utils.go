package utils

import (
	"fmt"
	"gale/engine"
	"gale/log"
	"math/rand"
	"regexp"

	"server/services/game/internal/pb"

	"google.golang.org/protobuf/proto"
)

// randInt32 生成随机整数[min, max]
func RandInt32(min, max int32) int32 {
	if min >= max {
		return min
	}
	return min + rand.Int31n(max-min+1)
}

// RandFloat32 生成随机浮点数[min, max]
func RandFloat32(min, max float32) float32 {
	if min >= max {
		return min
	}
	return min + rand.Float32()*(max-min)
}

// 发送错误消息
func SendError(conn engine.Connection, err error) {

	if err := conn.SendProtoMsg(uint32(pb.MsgID_MSG_ErrorInfoResponse), &pb.ErrorInfoResponse{
		Msg: err.Error(),
	}); err != nil {
		log.Errorf("发送错误消息失败: %v", err)
	}
}

// 发送消息
func SendMsg(conn engine.Connection, msgID uint32, msg proto.Message) {
	if err := conn.SendProtoMsg(msgID, msg); err != nil {
		log.Errorf("发送消息失败: %v", err)
	}
}

// 发送提示消息
func SendTip(conn engine.Connection, message string) {
	if err := conn.SendProtoMsg(uint32(pb.MsgID_MSG_TipResponse), &pb.TipResponse{
		Message: message,
	}); err != nil {
		log.Errorf("发送提示消息失败: %v", err)
	}
}



// ValidatePlayerName 验证角色名称
func ValidatePlayerName(name string) error {
	if name == "" {
		return fmt.Errorf("角色名称不能为空")
	}

	// 角色名长度限制：2-12个字符
	if len(name) < 2 {
		return fmt.Errorf("角色名称长度不能小于2")
	}
	if len(name) > 12 {
		return fmt.Errorf("角色名称长度不能大于12")
	}

	// 角色名只能包含中文、字母、数字
	pattern := `^[\p{Han}a-zA-Z0-9]+$`
	matched, err := regexp.MatchString(pattern, name)
	if err != nil {
		return fmt.Errorf("系统错误: %w", err)
	}
	if !matched {
		return fmt.Errorf("角色名称只能包含中文、字母、数字")
	}

	return nil
}

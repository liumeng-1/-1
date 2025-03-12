package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"gale/conf"
	"time"
)

// Authenticator 认证接口
type Authenticator interface {
	// Validate 验证认证数据
	Validate(data []byte) error
	// GeneratePacket 生成认证包(可选实现)
	GeneratePacket(appID string) ([]byte, error)
	// GetAuthPacketLength 获取认证包长度
	GetAuthPacketLength() int
}

// Handler 默认认证处理器实现
type Handler struct {
	config *conf.AuthConfig
}

// NewHandler 创建认证处理器
func NewHandler(cfg *conf.AuthConfig) Authenticator {
	return &Handler{
		config: cfg,
	}
}

// 获取认证包长度（最大长度）
func (h *Handler) GetAuthPacketLength() int {
	return 2 + 8 + 1 + 32 + 32 // 2(version) + 8(timestamp) + 1(appid_len) + 32(max_appid) + 32(signature) = 75字节
}

// Validate 验证认证包
func (h *Handler) Validate(data []byte) error {
	// 1. 检查认证包最小长度
	if len(data) < 11 { // 2(version) + 8(timestamp) + 1(appid_len)
		return fmt.Errorf("认证包长度不足")
	}

	// 2. 获取AppID长度
	appIDLen := int(data[10])
	if appIDLen <= 0 || appIDLen > 32 {
		return fmt.Errorf("AppID长度无效")
	}

	// 3. 检查完整包长度
	expectedLen := 11 + appIDLen + 32 // 11(header) + appid_len + 32(signature)
	if len(data) < expectedLen {
		return fmt.Errorf("认证包不完整")
	}

	// 4. 解析版本号(LittleEndian)
	version := binary.LittleEndian.Uint16(data[0:2])
	if version != 1 {
		return fmt.Errorf("不支持的版本号")
	}

	// 5. 解析时间戳(LittleEndian)
	timestamp := binary.LittleEndian.Uint64(data[2:10])
	now := uint64(time.Now().Unix())
	if now-timestamp > uint64(h.config.AuthTimeout.Seconds()) {
		return fmt.Errorf("认证包已过期")
	}

	// 6. 解析AppID
	appID := string(data[11 : 11+appIDLen])

	// 7. 获取签名
	signature := data[11+appIDLen : 11+appIDLen+32]

	// 8. 查找AppID对应的密钥
	secret, exists := h.config.AppSecrets[appID]
	if !exists {
		return fmt.Errorf("AppID不存在")
	}

	// 9. 验证签名
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(data[0 : 11+appIDLen]) // 对version+timestamp+appid_len+appid计算签名
	expectedMAC := mac.Sum(nil)

	if !hmac.Equal(signature, expectedMAC) {
		return fmt.Errorf("签名验证失败")
	}

	return nil
}

// GeneratePacket 生成认证包
func (h *Handler) GeneratePacket(appID string) ([]byte, error) {
	// 1. 检查AppID
	secret, exists := h.config.AppSecrets[appID]

	if !exists {
		return nil, fmt.Errorf("AppID不存在: %s", appID)
	}
	if len(appID) > 32 {
		return nil, fmt.Errorf("AppID长度超过限制: %d", len(appID))
	}

	// 2. 准备缓冲区
	buf := make([]byte, 2+8+1+len(appID)+32)

	// 3. 写入版本号(LittleEndian)
	binary.LittleEndian.PutUint16(buf[0:2], 1)

	// 4. 写入时间戳(LittleEndian)
	binary.LittleEndian.PutUint64(buf[2:10], uint64(time.Now().Unix()))

	// 5. 写入AppID长度
	buf[10] = byte(len(appID))

	// 6. 写入AppID
	copy(buf[11:], []byte(appID))

	// 7. 计算签名
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(buf[0 : 11+len(appID)])
	signature := mac.Sum(nil)

	// 8. 写入签名
	copy(buf[11+len(appID):], signature)

	return buf, nil
}

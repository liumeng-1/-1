package auth

import (
	"gale/conf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"

	"testing"
	"time"
)

// TestValidate 测试认证包验证
func TestValidate(t *testing.T) {
	// 创建认证处理器
	handler := NewHandler(&conf.AuthConfig{
		Enabled:     true,
		AuthTimeout: 30 * time.Second,
		AppSecrets: map[string]string{
			"test_app": "test_secret",
		},
	})

	tests := []struct {
		name    string
		setup   func() []byte
		wantErr bool
	}{
		{
			name: "正常认证包",
			setup: func() []byte {
				// 生成正常的认证包
				return generateTestPacket("test_app", "test_secret", time.Now().Unix())
			},
			wantErr: false,
		},
		{
			name: "包长度不足",
			setup: func() []byte {
				return []byte{0x00, 0x01} // 只有版本号
			},
			wantErr: true,
		},
		{
			name: "AppID长度无效",
			setup: func() []byte {
				packet := make([]byte, 11)
				binary.LittleEndian.PutUint16(packet[0:2], 1) // 版本号
				binary.LittleEndian.PutUint64(packet[2:10], uint64(time.Now().Unix()))
				packet[10] = 33 // AppID长度超过32
				return packet
			},
			wantErr: true,
		},
		{
			name: "认证包不完整",
			setup: func() []byte {
				packet := make([]byte, 15)
				binary.LittleEndian.PutUint16(packet[0:2], 1) // 版本号
				binary.LittleEndian.PutUint64(packet[2:10], uint64(time.Now().Unix()))
				packet[10] = 4 // AppID长度
				copy(packet[11:], []byte("test"))
				return packet
			},
			wantErr: true,
		},
		{
			name: "版本号不支持",
			setup: func() []byte {
				packet := generateTestPacket("test_app", "test_secret", time.Now().Unix())
				binary.LittleEndian.PutUint16(packet[0:2], 2) // 修改版本号为2
				return packet
			},
			wantErr: true,
		},
		{
			name: "认证包过期",
			setup: func() []byte {
				expiredTime := time.Now().Add(-31 * time.Second).Unix()
				return generateTestPacket("test_app", "test_secret", expiredTime)
			},
			wantErr: true,
		},
		{
			name: "AppID不存在",
			setup: func() []byte {
				return generateTestPacket("invalid_app", "test_secret", time.Now().Unix())
			},
			wantErr: true,
		},
		{
			name: "签名验证失败",
			setup: func() []byte {
				packet := generateTestPacket("test_app", "wrong_secret", time.Now().Unix())
				return packet
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			packet := tt.setup()
			err := handler.Validate(packet)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && err != nil {
				t.Error("期望验证通过，但是失败了")
			}
		})
	}
}

// TestGeneratePacket 测试认证包生成
func TestGeneratePacket(t *testing.T) {
	handler := NewHandler(&conf.AuthConfig{
		Enabled:     true,
		AuthTimeout: 30 * time.Second,
		AppSecrets: map[string]string{
			"test_app": "test_secret",
		},
	})

	tests := []struct {
		name    string
		appID   string
		wantErr bool
	}{
		{
			name:    "正常生成",
			appID:   "test_app",
			wantErr: false,
		},
		{
			name:    "AppID不存在",
			appID:   "invalid_app",
			wantErr: true,
		},
		{
			name:    "AppID过长",
			appID:   "test_app_with_very_long_name_exceeds_limit",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			packet, err := handler.GeneratePacket(tt.appID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GeneratePacket() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				// 验证生成的包
				err := handler.Validate(packet)
				if err != nil {
					t.Errorf("验证生成的认证包失败: %v", err)
				}

			}
		})
	}
}

// generateTestPacket 生成测试用的认证包
func generateTestPacket(appID, secret string, timestamp int64) []byte {
	// 1. 准备缓冲区
	buf := make([]byte, 2+8+1+len(appID)+32)

	// 2. 写入版本号(LittleEndian)
	binary.LittleEndian.PutUint16(buf[0:2], 1)

	// 3. 写入时间戳(LittleEndian)
	binary.LittleEndian.PutUint64(buf[2:10], uint64(timestamp))

	// 4. 写入AppID长度
	buf[10] = byte(len(appID))

	// 5. 写入AppID
	copy(buf[11:], []byte(appID))

	// 6. 计算签名
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(buf[0 : 11+len(appID)])
	signature := mac.Sum(nil)

	// 7. 写入签名
	copy(buf[11+len(appID):], signature)

	return buf
}

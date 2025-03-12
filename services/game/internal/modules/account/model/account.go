package model

import (
	"time"
)

// Vip 会员信息
type Vip struct {
	Level int32 `bson:"level"` // 会员等级
	Exp   int64 `bson:"exp"`   // 会员经验
	
}

// Account 账号信息
type Account struct {
	ID             uint32    `bson:"_id"`              // 账号ID
	UserName       string    `bson:"user_name"`        // 账号
	Password       string    `bson:"password"`         // 密码(加密后)
	SecurityCode   string    `bson:"security_code"`    // 安全码
	LastChangeTime time.Time `bson:"last_change_time"` // 最后修改密码时间
	PasswordHash   string    `bson:"password_hash"`    // 密码哈希

	Status uint8 `bson:"status"` // 账号状态

	LastLoginIP       string `bson:"last_login_ip"`        // 最后登录IP
	LastLoginDevice   string `bson:"last_login_device"`    // 最后登录设备
	LastLoginPlatform string `bson:"last_login_platform"`  //最后登入的平台
	LastLoginDeviceID string `bson:"last_login_device_id"` //最后登入的设备ID
	Vip               Vip    `bson:"vip"`                  // 会员信息
	LastLoginTime time.Time `bson:"last_login_time"` // 最后登录时间

	CreateTime time.Time `bson:"create_time"` // 创建时间

	BanTime   time.Time `bson:"ban_time"`   // 封禁时间
	BanReason string    `bson:"ban_reason"` // 封禁原因

	// 游戏数据
	Players []uint32 `bson:"players"`  // 角色ID列表(按创建顺序,最多6个)
	YuanBao int64    `bson:"yuan_bao"` // 仙玉
}

// AccountStatus 账号状态
const (
	AccountStatusNormal   uint8 = 0 // 正常
	AccountStatusDisabled uint8 = 1 // 禁用
	AccountStatusDeleted  uint8 = 2 // 删除
)

// NewAccount 创建账号
func NewAccount(id uint32, username, password, securityCode, passwordHash string) *Account {
	now := time.Now()
	return &Account{
		ID:           id,
		UserName:     username,
		Password:     password,
		SecurityCode: securityCode,

		PasswordHash:   passwordHash,
		Status:         AccountStatusNormal,
		CreateTime:     now,
		Players:        make([]uint32, 0, 6), // 初始化角色ID数组，容量为6
		YuanBao:        0,
		LastChangeTime: now,
	}
}

// 更新登录信息
func (a *Account) UpdateLoginInfo(clientIP, device, platform, deviceID string) {
	now := time.Now()
	a.LastLoginIP = clientIP
	a.LastLoginDevice = device
	a.LastLoginPlatform = platform
	a.LastLoginDeviceID = deviceID
	a.LastLoginTime = now

}

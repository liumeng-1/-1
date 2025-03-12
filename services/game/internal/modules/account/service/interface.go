package service

import (
	"context"
	"server/services/game/internal/modules/account/model"
	"time"
)

// Service 账号服务接口
type Service interface {
	// Login 登录账号
	Login(ctx context.Context, username, password, clientIP, device, platform, deviceID string) (*model.Account, error)

	// Register 注册账号
	Register(ctx context.Context, username, password, securityCode string) error

	// GetYuanBao 获取仙玉余额
	GetYuanBao(ctx context.Context, accountID uint32) (int64, error)

	// AddYuanBao 增加仙玉
	AddYuanBao(ctx context.Context, accountID uint32, amount int64) error

	// DeductYuanBao 扣除仙玉
	DeductYuanBao(ctx context.Context, accountID uint32, amount int64) error

	// BanAccount 封禁账号
	BanAccount(ctx context.Context, accountID uint32, reason string, duration time.Duration) error

	// UnbanAccount 解封账号
	UnbanAccount(ctx context.Context, accountID uint32) error

	// GetBanInfo 获取封禁信息
	GetBanInfo(ctx context.Context, accountID uint32) (reason string, banTime time.Time, err error)

	// AddPlayer 添加角色到账号
	AddPlayer(ctx context.Context, accountID uint32, playerID uint32) error

	// GetPlayersByAccountID 获取账号下的所有角色ID
	GetPlayersByAccountID(ctx context.Context, accountID uint32) ([]uint32, error)

	// RemovePlayer 从账号中移除角色
	RemovePlayer(ctx context.Context, accountID uint32, playerID uint32) error
}

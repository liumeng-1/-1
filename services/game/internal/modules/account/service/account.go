package service

import (
	"context"

	"fmt"

	"time"

	"gale/log"

	"server/services/game/internal/common/cache"
	"server/services/game/internal/modules/account/config"
	"server/services/game/internal/modules/account/model"

	"gale/conf"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// AccountService 账号服务
type AccountService struct {
	cache     cache.Cache[uint32, *model.Account]
	config    *config.Config
	validator *Validator
}

// 编译期检查是否实现了 Service 接口
var _ Service = (*AccountService)(nil)

// NewAccountService 创建账号服务
func NewAccountService(mongoDatabase *mongo.Database, redisClient *redis.Client) Service {
	// 创建账号缓存
	accountCache, err := cache.NewCache[uint32, *model.Account](
		cache.WithMongo(mongoDatabase.Collection("account")),
		cache.WithRedis(redisClient),
		cache.WithLevel(cache.AllLevels),
		cache.WithKeyPrefix("account"),
		cache.WithExpireTime(time.Hour*24), // 设置24小时过期
	)
	if err != nil {
		panic("创建account缓存失败:" + err.Error())
	}

	config := new(config.Config)
	if err := conf.LoadAndWatch(fmt.Sprintf("configs/%s.yaml", "account"), config); err != nil {
		log.Errorf("加载账号配置失败: %v, 使用默认配置", err)
	}

	service := &AccountService{
		cache:     accountCache,
		config:    config,
		validator: NewValidator(),
	}

	return service
}

// GetYuanBao 获取仙玉余额
func (s *AccountService) GetYuanBao(ctx context.Context, accountID uint32) (int64, error) {
	account, err := s.cache.Get(ctx, accountID)
	if err != nil {
		return 0, fmt.Errorf("查询账号失败: %w", err)
	}
	return account.YuanBao, nil
}

// AddYuanBao 增加仙玉
func (s *AccountService) AddYuanBao(ctx context.Context, accountID uint32, amount int64) error {
	account, err := s.cache.Get(ctx, accountID)
	if err != nil {
		return fmt.Errorf("查询账号失败: %w", err)
	}
	return s.cache.Update(ctx, accountID, account, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"yuan_bao": amount,
			},
		},
	})
}

// DeductYuanBao 扣除仙玉
func (s *AccountService) DeductYuanBao(ctx context.Context, accountID uint32, amount int64) error {
	// 先查询余额
	account, err := s.cache.Get(ctx, accountID)
	if err != nil {
		return fmt.Errorf("查询账号失败: %w", err)
	}

	// 检查余额是否足够
	if account.YuanBao < amount {
		return fmt.Errorf("仙玉不足")
	}
	return s.cache.Update(ctx, accountID, account, cache.UpdateOption{
		Update: bson.M{
			"$inc": bson.M{
				"yuan_bao": -amount,
			},
		},
	})
}

// BanAccount 封禁账号
func (s *AccountService) BanAccount(ctx context.Context, accountID uint32, reason string, duration time.Duration) error {
	// 验证封禁原因
	if err := s.validator.ValidateBanReason(reason); err != nil {
		return err
	}

	// 验证封禁时长
	if err := s.validator.ValidateBanDuration(int64(duration.Seconds())); err != nil {
		return err
	}

	// 检查账号是否存在
	account, err := s.cache.Get(ctx, accountID)
	if err != nil {
		return fmt.Errorf("查询账号失败: %w", err)
	}

	// 设置封禁信息
	banTime := time.Now().Add(duration)
	updates := bson.M{
		"$set": bson.M{
			"status":     model.AccountStatusDisabled,
			"ban_time":   banTime,
			"ban_reason": reason,
		},
	}

	if err := s.cache.Update(ctx, accountID, account, cache.UpdateOption{
		Update: updates,
	}); err != nil {
		return fmt.Errorf("更新账号状态失败: %w", err)
	}

	return nil
}

// UnbanAccount 解封账号
func (s *AccountService) UnbanAccount(ctx context.Context, accountID uint32) error {
	// 获取账号信息
	account, err := s.cache.Get(ctx, accountID)
	if err != nil {
		return fmt.Errorf("查询账号失败: %w", err)
	}

	// 检查是否被封禁
	if account.Status != model.AccountStatusDisabled {
		return fmt.Errorf("账号未被封禁")
	}

	// 更新账号状态
	updates := bson.M{
		"$set": bson.M{
			"status":     model.AccountStatusNormal,
			"ban_time":   time.Time{},
			"ban_reason": "",
		},
	}

	if err := s.cache.Update(ctx, accountID, account, cache.UpdateOption{
		Update: updates,
	}); err != nil {
		return fmt.Errorf("更新账号状态失败: %w", err)
	}

	return nil
}

// GetBanInfo 获取封禁信息
func (m *AccountService) GetBanInfo(ctx context.Context, accountID uint32) (reason string, banTime time.Time, err error) {
	account, err := m.cache.Get(ctx, accountID)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("查询账号失败: %v", err)
	}
	if account == nil {
		return "", time.Time{}, fmt.Errorf("账号未被封禁")
	}

	if account.Status != model.AccountStatusDisabled {
		return "", time.Time{}, fmt.Errorf("账号未被封禁")
	}

	return account.BanReason, account.BanTime, nil
}

// AddPlayer 添加角色到账号
func (s *AccountService) AddPlayer(ctx context.Context, accountID uint32, playerID uint32) error {
	account, err := s.cache.Get(ctx, accountID)
	if err != nil {
		return fmt.Errorf("查询账号失败: %w", err)
	}
	if account == nil {
		return fmt.Errorf("账号未找到")
	}
	//检查是否超过角色最大数量
	playerCount := len(account.Players)
	if playerCount >= s.config.MaxPlayers {
		return fmt.Errorf("创建角色不能超过%d个", s.config.MaxPlayers)
	}
	return s.cache.Update(ctx, accountID, account, cache.UpdateOption{
		Update: bson.M{
			"$push": bson.M{
				"players": playerID,
			},
		},
	})
}

// GetPlayersByAccountID 获取账号下的所有角色ID
func (m *AccountService) GetPlayersByAccountID(ctx context.Context, accountID uint32) ([]uint32, error) {
	account, err := m.cache.Get(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("查询账号失败: %w", err)
	}
	return account.Players, nil
}

// RemovePlayer 从账号中移除角色
func (s *AccountService) RemovePlayer(ctx context.Context, accountID uint32, playerID uint32) error {
	account, err := s.cache.Get(ctx, accountID)
	if err != nil {
		return fmt.Errorf("查询账号失败: %w", err)
	}
	return s.cache.Update(ctx, accountID, account, cache.UpdateOption{
		Update: bson.M{
			"$pull": bson.M{
				"players": playerID,
			},
		},
	})
}

// Login 登录账号
func (s *AccountService) Login(ctx context.Context, username, password, clientIP, device, platform, deviceID string) (*model.Account, error) {
	// 验证用户名
	if err := s.validator.ValidateUsername(username); err != nil {
		return nil, err
	}

	// 查找账号
	account, err := s.cache.FindOne(ctx, bson.M{"user_name": username})
	if err != nil && err != cache.ErrNotFound {
		return nil, fmt.Errorf("查询账号失败: %w", err)
	}
	if account == nil {
		return nil, fmt.Errorf("账号不存在")
	}
	// 验证密码
	valid, err := VerifyPassword(password, account.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("验证密码失败: %w", err)
	}
	if !valid {
		return nil, fmt.Errorf("密码错误")
	}
	//检查仙玉是否为负数
	if account.YuanBao < 0 {
		return nil, fmt.Errorf("您仙玉为负数，暂不能登录。")
	}
	// 检查账号状态
	if account.Status == model.AccountStatusDisabled {
		if time.Now().Before(account.BanTime) {
			return nil, fmt.Errorf("账号已被封禁至%s", account.BanTime.Format("2006-01-02 15:04:05"))
		}
		// 已过解封时间,自动解封
		if err = s.cache.Update(ctx, account.ID, account, cache.UpdateOption{
			Update: bson.M{
				"$set": bson.M{
					"status": model.AccountStatusNormal,
				},
			},
		}); err != nil {
			return nil, fmt.Errorf("解封账号失败: %w", err)
		}
		account.Status = model.AccountStatusNormal
	}

	// 更新登录信息
	account.UpdateLoginInfo(clientIP, device, platform, deviceID)

	updates := bson.M{
		"$set": bson.M{
			"last_login_time":      account.LastLoginTime,
			"last_login_ip":        account.LastLoginIP,
			"last_login_device":    account.LastLoginDevice,
			"last_login_platform":  account.LastLoginPlatform,
			"last_login_device_id": account.LastLoginDeviceID,
		},
	}

	err = s.cache.Update(ctx, account.ID, account, cache.UpdateOption{
		Update: updates,
	})
	if err != nil {
		return nil, fmt.Errorf("更新登录信息失败: %w", err)
	}

	return account, nil
}

// Register 注册账号
func (s *AccountService) Register(ctx context.Context, username, password string, securityCode string) error {
	// 验证请求
	if err := s.validator.ValidateUsername(username); err != nil {
		return err
	}

	if err := s.validator.ValidatePassword(password); err != nil {
		return err
	}

	if err := s.validator.ValidateSecurityCode(securityCode); err != nil {
		return err
	}

	// 检查用户名是否存在
	account, err := s.cache.FindOne(ctx, bson.M{"user_name": username})
	if err != nil && err != cache.ErrNotFound {
		return fmt.Errorf("查询账号失败: %w", err)
	}
	if account != nil {
		return fmt.Errorf("账号已存在")
	}

	// 生成密码哈希
	passwordHash, err := GenerateHash(password, nil)
	if err != nil {
		return fmt.Errorf("生成密码哈希失败: %w", err)
	}

	id, err := s.cache.GetNextID(ctx)
	if err != nil {
		return fmt.Errorf("获取账号ID失败: %w", err)
	}

	newAccount := model.NewAccount(id, username, password, securityCode, string(passwordHash))

	if err := s.cache.Set(ctx, newAccount.ID, newAccount); err != nil {
		return fmt.Errorf("保存账号失败: %w", err)
	}

	return nil
}

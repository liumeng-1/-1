package service

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	testMongoURI  = "mongodb://admin:123456@localhost:27017"
	testRedisAddr = "localhost:6379"
)

// setupTestService 设置测试服务
func setupTestService(t *testing.T) (*AccountService, func()) {
	// 连接测试MongoDB
	ctx := context.Background()
	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(testMongoURI))
	if err != nil {
		t.Fatalf("连接MongoDB失败: %v", err)
	}

	// 连接测试Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr: testRedisAddr,
		DB:   0,
	})

	// 创建测试数据库
	mongoDatabase := mongoClient.Database("test_game")

	// 验证连接
	if err := mongoClient.Ping(ctx, nil); err != nil {
		t.Fatalf("MongoDB连接测试失败: %v", err)
	}
	if err := redisClient.Ping(ctx).Err(); err != nil {
		t.Fatalf("Redis连接测试失败: %v", err)
	}

	// 确保account集合存在并创建索引
	accountColl := mongoDatabase.Collection("account")
	_, err = accountColl.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{"user_name", 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		t.Fatalf("创建MongoDB索引失败: %v", err)
	}

	// 创建服务
	service := NewAccountService(mongoDatabase, redisClient)

	// 清理函数
	cleanup := func() {
		// 清理测试数据
		mongoDatabase.Drop(ctx)
		redisClient.FlushDB(ctx)

		// 关闭连接
		mongoClient.Disconnect(ctx)
		redisClient.Close()
	}

	return service.(*AccountService), cleanup
}

func TestAccountService_GetYuanBao(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	ctx := context.Background()

	// 注册一个测试账号
	err := service.Register(ctx, "test_user", "password123", "135246")
	if err != nil {
		t.Fatalf("注册账号失败: %v", err)
	}

	// 登录账号
	account, err := service.Login(ctx, "test_user", "password123", "127.0.0.1", "test", "test", "test")
	if err != nil {
		t.Fatalf("登录账号失败: %v", err)
	}
	t.Logf("登录成功，账号ID: %d", account.ID)

	// 测试获取仙玉
	yuanbao, err := service.GetYuanBao(ctx, account.ID)
	if err != nil {
		t.Fatalf("获取仙玉失败: %v", err)
	}
	assert.Equal(t, int64(0), yuanbao) // 新账号仙玉应该为0
}

func TestAccountService_AddYuanBao(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	ctx := context.Background()

	// 注册一个测试账号
	err := service.Register(ctx, "test_user", "password123", "135246")
	assert.NoError(t, err)

	// 查找账号ID
	account, err := service.Login(ctx, "test_user", "password123", "127.0.0.1", "test", "test", "test")
	assert.NoError(t, err)

	// 测试增加仙玉
	err = service.AddYuanBao(ctx, account.ID, 100)
	assert.NoError(t, err)

	// 验证余额
	yuanbao, err := service.GetYuanBao(ctx, account.ID)
	assert.NoError(t, err)
	assert.Equal(t, int64(100), yuanbao)
}

func TestAccountService_DeductYuanBao(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	ctx := context.Background()

	// 注册一个测试账号
	err := service.Register(ctx, "test_user", "password123", "135246")
	assert.NoError(t, err)

	// 查找账号ID
	account, err := service.Login(ctx, "test_user", "password123", "127.0.0.1", "test", "test", "test")
	assert.NoError(t, err)

	// 先增加仙玉
	err = service.AddYuanBao(ctx, account.ID, 100)
	assert.NoError(t, err)

	// 测试扣除仙玉
	err = service.DeductYuanBao(ctx, account.ID, 50)
	assert.NoError(t, err)

	// 验证余额
	yuanbao, err := service.GetYuanBao(ctx, account.ID)
	assert.NoError(t, err)
	assert.Equal(t, int64(50), yuanbao)
}

func TestAccountService_DeductYuanBao_InsufficientBalance(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	ctx := context.Background()

	// 注册一个测试账号
	err := service.Register(ctx, "test_user", "password123", "135246")
	assert.NoError(t, err)

	// 查找账号ID
	account, err := service.Login(ctx, "test_user", "password123", "127.0.0.1", "test", "test", "test")
	assert.NoError(t, err)

	// 测试扣除超过余额的仙玉
	err = service.DeductYuanBao(ctx, account.ID, 100)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "仙玉不足")
}

func TestAccountService_Register(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	ctx := context.Background()

	tests := []struct {
		name         string
		username     string
		password     string
		securityCode string
		wantErr      bool
		errContains  string
	}{
		{
			name:         "正常注册",
			username:     "test_user1",
			password:     "password123",
			securityCode: "135246",
			wantErr:      false,
		},
		{
			name:         "重复注册",
			username:     "test_user1",
			password:     "password123",
			securityCode: "135246",
			wantErr:      true,
			errContains:  "账号已存在",
		},
		{
			name:         "用户名太短",
			username:     "te",
			password:     "password123",
			securityCode: "135246",
			wantErr:      true,
			errContains:  "用户名长度不能小于4个字符",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.Register(ctx, tt.username, tt.password, tt.securityCode)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAccountService_Login(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	ctx := context.Background()

	// 先注册一个账号
	err := service.Register(ctx, "test_user", "password123", "135246")
	assert.NoError(t, err)

	tests := []struct {
		name        string
		username    string
		password    string
		wantErr     bool
		errContains string
	}{
		{
			name:     "正常登录",
			username: "test_user",
			password: "password123",
			wantErr:  false,
		},
		{
			name:        "密码错误",
			username:    "test_user",
			password:    "wrongpass",
			wantErr:     true,
			errContains: "密码错误",
		},
		{
			name:        "账号不存在",
			username:    "nonexistent",
			password:    "password123",
			wantErr:     true,
			errContains: "账号不存在",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := service.Login(ctx, tt.username, tt.password, "127.0.0.1", "test", "test", "test")
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, account)
				assert.Equal(t, tt.username, account.UserName)
			}
		})
	}
}

func TestAccountService_BanAndUnban(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	ctx := context.Background()

	// 注册并登录一个账号
	err := service.Register(ctx, "test_user", "password123", "135246")
	assert.NoError(t, err)

	account, err := service.Login(ctx, "test_user", "password123", "127.0.0.1", "test", "test", "test")
	assert.NoError(t, err)

	// 测试封禁
	banReason := "违规行为"
	err = service.BanAccount(ctx, account.ID, banReason, time.Hour*24)
	assert.NoError(t, err)

	// 验证封禁状态
	reason, banTime, err := service.GetBanInfo(ctx, account.ID)
	assert.NoError(t, err)
	assert.Equal(t, banReason, reason)
	assert.NotZero(t, banTime)

	// 尝试登录被封禁的账号
	_, err = service.Login(ctx, "test_user", "password123", "127.0.0.1", "test", "test", "test")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "账号已被封禁")

	// 测试解封
	err = service.UnbanAccount(ctx, account.ID)
	assert.NoError(t, err)

	// 验证可以重新登录
	account, err = service.Login(ctx, "test_user", "password123", "127.0.0.1", "test", "test", "test")
	assert.NoError(t, err)
}

func TestAccountService_PlayerManagement(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	ctx := context.Background()

	// 注册并登录一个账号
	err := service.Register(ctx, "test_user", "password123", "135246")
	assert.NoError(t, err)

	account, err := service.Login(ctx, "test_user", "password123", "127.0.0.1", "test", "test", "test")
	assert.NoError(t, err)

	// 测试添加角色
	playerID := uint32(1001)
	err = service.AddPlayer(ctx, account.ID, playerID)
	assert.NoError(t, err)

	// 获取角色列表
	players, err := service.GetPlayersByAccountID(ctx, account.ID)
	assert.NoError(t, err)
	assert.Contains(t, players, playerID)

	// 测试移除角色
	err = service.RemovePlayer(ctx, account.ID, playerID)
	assert.NoError(t, err)

	// 验证角色已被移除
	players, err = service.GetPlayersByAccountID(ctx, account.ID)
	assert.NoError(t, err)
	assert.NotContains(t, players, playerID)

	// 测试添加超过最大数量的角色
	for i := uint32(0); i < 10; i++ {
		err = service.AddPlayer(ctx, account.ID, 2000+i)
		if i >= 6 { // 假设最大角色数量为6
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "创建角色不能超过")
			break
		} else {
			assert.NoError(t, err)
		}
	}
}

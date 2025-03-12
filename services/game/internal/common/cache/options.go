package cache

import (
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
)

// Config 缓存配置
type Config struct {
	redisClient *redis.Client
	mongoCol    *mongo.Collection
	level       CacheLevel
	expireTime  time.Duration
	cleanupTime time.Duration
	keyPrefix   string
	serializer  string // 新增: 序列化方式 "json" 或 "msgpack"
}

// DefaultConfig 默认配置
var DefaultConfig = Config{
	level:       LocalOnly,
	expireTime:  time.Hour,
	cleanupTime: time.Minute * 5,
	keyPrefix:   "",
	serializer:  "msgpack", // 默认使用 msgpack
}

// Option 配置选项函数类型
type Option func(*Config) error

// WithExpireTime 设置过期时间
func WithExpireTime(d time.Duration) Option {
	return func(c *Config) error {
		if d <= 0 {
			return fmt.Errorf("过期时间必须大于0")
		}
		c.expireTime = d
		return nil
	}
}

// WithCleanupTime 设置清理时间
func WithCleanupTime(d time.Duration) Option {
	return func(c *Config) error {
		if d <= 0 {
			return fmt.Errorf("清理时间必须大于0")
		}
		c.cleanupTime = d
		return nil
	}
}

// WithKeyPrefix 设置键前缀
func WithKeyPrefix(prefix string) Option {
	return func(c *Config) error {
		if prefix == "" {
			return fmt.Errorf("键前缀不能为空")
		}
		c.keyPrefix = prefix + ":"
		return nil
	}
}

// WithLevel 设置缓存级别
func WithLevel(level CacheLevel) Option {
	return func(c *Config) error {
		if level > AllLevels {
			return fmt.Errorf("无效的缓存级别")
		}
		c.level = level
		return nil
	}
}

// WithRedis 设置Redis客户端
func WithRedis(client *redis.Client) Option {
	return func(c *Config) error {
		if client == nil {
			return fmt.Errorf("Redis客户端不能为空")
		}
		c.redisClient = client
		return nil
	}
}

// WithMongo 设置MongoDB集合
func WithMongo(col *mongo.Collection) Option {
	return func(c *Config) error {
		if col == nil {
			return fmt.Errorf("MongoDB集合不能为空")
		}
		c.mongoCol = col
		return nil
	}
}

// WithSerializer 设置序列化方式
func WithSerializer(serializer string) Option {
	return func(cfg *Config) error {
		if serializer != "json" && serializer != "msgpack" {
			return fmt.Errorf("不支持的序列化方式: %s", serializer)
		}
		cfg.serializer = serializer
		return nil
	}
}

// validateConfig 验证配置的合法性
func validateConfig(cfg *Config) error {
	switch cfg.level {
	case LocalOnly:
		// 本地缓存模式不需要额外验证

	case LocalAndRedis:
		// 检查Redis配置
		if cfg.redisClient == nil {
			return fmt.Errorf("LocalAndRedis模式需要配置Redis客户端")
		}

	case AllLevels:
		// 检查Redis配置
		if cfg.redisClient == nil {
			return fmt.Errorf("AllLevels模式需要配置Redis客户端")
		}
		// 检查MongoDB配置
		if cfg.mongoCol == nil {
			return fmt.Errorf("AllLevels模式需要配置MongoDB集合")
		}

	default:
		return fmt.Errorf("未知的缓存级别: %v", cfg.level)
	}

	// 检查其他通用配置
	if cfg.expireTime <= 0 {
		return fmt.Errorf("过期时间必须大于0")
	}
	if cfg.keyPrefix == "" {
		return fmt.Errorf("键前缀不能为空")
	}

	return nil
}

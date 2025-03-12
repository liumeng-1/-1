package config

import (
	"fmt"

	"time"
)

// Config 游戏服务配置
type Config struct {
	// 服务器配置
	Server struct {
		Name string `json:"name" default:"game"`
		Host string `json:"host" default:"127.0.0.1"`
		Port int    `json:"port" default:"18001"`
	} `json:"server"`

	// 游戏配置
	Game struct {
		Version       string `json:"version" default:"1.0.0"`            // 游戏版本
		DataTablePath string `json:"dataTablePath" default:"data/table"` // 数据表路径
	} `json:"game"`

	// MongoDB配置
	MongoConfig struct {
		Uri         string        `json:"uri" default:"mongodb://localhost:27017"`
		Database    string        `json:"database" default:"mhxy_game"`
		MaxPoolSize int           `json:"maxPoolSize" default:"100"`
		Timeout     time.Duration `json:"timeout" default:"10s"`
	} `json:"mongo"`

	// Redis配置
	RedisConfig struct {
		Host     string `json:"host" default:"localhost"`
		Port     int    `json:"port" default:"6379"`
		Password string `json:"password,omitempty"`
		Db       int    `json:"db" default:"0"`
		PoolSize int    `json:"poolSize" default:"100"`
	} `json:"redis"`

	// 日志配置
	Log struct {
		Level      string `json:"level" default:"info"`
		Format     string `json:"format" default:"console"`
		Output     string `json:"output" default:"stdout"`
		MaxSize    int    `json:"max_size" default:"500"`
		MaxBackups int    `json:"max_backups" default:"30"`
		MaxAge     int    `json:"max_age" default:"90"`
		Compress   bool   `json:"compress" default:"true"`
	} `json:"log"`

	// 指标配置
	Metrics struct {
		Enabled bool `json:"enabled" default:"true"` // 是否启用指标收集
		// Prometheus相关配置
		Prometheus struct {
			Port            int           `json:"port" default:"9091"`            // 监听端口
			Path            string        `json:"path" default:"/metrics"`        // 指标路径
			CollectInterval time.Duration `json:"collect_interval" default:"15s"` // 指标收集间隔
		} `json:"prometheus"`
	} `json:"metrics"`
}

// Validate 验证配置
func (c *Config) Validate() error {
	// 验证服务器配置
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("port必须在1-65535之间")
	}

	// 验证日志配置
	if c.Log.Level == "" {
		return fmt.Errorf("log.level不能为空")
	}
	if c.Log.Format == "" {
		return fmt.Errorf("log.format不能为空")
	}

	// 验证MongoDB配置
	if c.MongoConfig.Uri == "" {
		return fmt.Errorf("MongoDB URI不能为空")
	}
	if c.MongoConfig.Database == "" {
		return fmt.Errorf("MongoDB数据库名不能为空")
	}
	if c.MongoConfig.MaxPoolSize <= 0 {
		return fmt.Errorf("MongoDB最大连接池大小必须大于0")
	}
	if c.MongoConfig.Timeout <= 0 {
		return fmt.Errorf("MongoDB超时时间必须大于0")
	}

	// 验证Redis配置
	if c.RedisConfig.Host == "" {
		return fmt.Errorf("Redis主机地址不能为空")
	}
	if c.RedisConfig.Port <= 0 || c.RedisConfig.Port > 65535 {
		return fmt.Errorf("Redis端口必须在1-65535之间")
	}
	if c.RedisConfig.Db < 0 {
		return fmt.Errorf("Redis数据库编号不能为负数")
	}
	if c.RedisConfig.PoolSize <= 0 {
		return fmt.Errorf("Redis连接池大小必须大于0")
	}

	return nil
}

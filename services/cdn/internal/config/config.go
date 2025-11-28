package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config CDN服务器配置
type Config struct {
	Port       int    `yaml:"port"`        // 服务端口
	Host       string `yaml:"host"`        // 服务地址
	StorageDir string `yaml:"storage_dir"` // 存储目录
	AdminKey   string `yaml:"admin_key"`   // 管理员密钥
	Debug      bool   `yaml:"debug"`       // 是否开启调试模式
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	workDir, err := os.Getwd()
	if err != nil {
		fmt.Printf("错误: 获取工作目录失败: %v，将使用相对路径\n", err)
		workDir = "."
	}

	return &Config{
		Port:       8080,
		Host:       "0.0.0.0",
		StorageDir: filepath.Join(workDir, "storage"),
		AdminKey:   "qq381990860",
	}
}

// LoadConfig 从文件加载配置
func LoadConfig(configPath string) (*Config, error) {
	cfg := DefaultConfig()

	absPath, err := filepath.Abs(configPath)
	if err != nil {
		return cfg, fmt.Errorf("获取配置文件绝对路径失败: %v", err)
	}

	// 检查配置文件是否存在
	_, err = os.Stat(absPath)
	if os.IsNotExist(err) {
		fmt.Printf("[提示] 配置文件不存在，将创建默认配置: %s\n", absPath)
		if err := SaveConfig(absPath, cfg); err != nil {
			return cfg, fmt.Errorf("创建默认配置文件失败: %v", err)
		}
		fmt.Println("[成功] 已创建默认配置文件")
		return cfg, nil
	}

	// 读取配置文件
	content, err := os.ReadFile(absPath)
	if err != nil {
		return cfg, fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 解析YAML配置
	if err := yaml.Unmarshal(content, cfg); err != nil {
		return cfg, fmt.Errorf("解析配置文件失败: %v", err)
	}

	// 验证配置
	if err := validateConfig(cfg); err != nil {
		return cfg, fmt.Errorf("配置验证失败: %v", err)
	}

	return cfg, nil
}

// SaveConfig 保存配置到文件
func SaveConfig(configPath string, cfg *Config) error {
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %v", err)
	}

	content, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %v", err)
	}

	if err := os.WriteFile(configPath, content, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %v", err)
	}

	return nil
}

// validateConfig 验证配置是否有效
func validateConfig(cfg *Config) error {
	if cfg.Port <= 0 || cfg.Port > 65535 {
		return fmt.Errorf("无效的端口号: %d", cfg.Port)
	}

	if cfg.StorageDir == "" {
		return fmt.Errorf("存储目录不能为空")
	}

	if cfg.AdminKey == "" {
		return fmt.Errorf("管理员密钥不能为空")
	}

	return nil
}

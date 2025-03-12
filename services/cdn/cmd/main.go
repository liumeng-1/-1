package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"

	"server/services/cdn/internal/config"
	"server/services/cdn/internal/service"
)

//go:embed static/*
var staticFiles embed.FS

func main() {

	// 获取当前工作目录
	workDir, err := os.Getwd()
	if err != nil {
		fmt.Printf("错误: 获取工作目录失败: %v\n", err)
		os.Exit(1)
	}

	// 加载配置文件
	configPath := filepath.Join(workDir, "configs", "cdn.yaml")
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		fmt.Printf("错误: 加载配置文件失败: %v\n", err)
		os.Exit(1)
	}

	// 确保存储目录存在
	if err := os.MkdirAll(cfg.StorageDir, 0755); err != nil {
		fmt.Printf("错误: 创建存储目录失败: %v\n", err)
		os.Exit(1)
	}

	// 创建服务器实例
	server := service.NewCDNServer(cfg, staticFiles)

	// 启动服务器
	if err := server.Start(); err != nil {
		fmt.Printf("\n错误: %v\n", err)
		fmt.Println("原因: 端口被占用或权限不足")
		os.Exit(1)
	}
}

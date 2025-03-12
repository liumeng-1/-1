package service

import (
	"fmt"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"

	"server/services/cdn/internal/config"
	"server/services/cdn/internal/handler"
	"server/services/cdn/internal/middleware"
)

// CDNServer CDN服务器
type CDNServer struct {
	config   *config.Config // 配置信息
	router   *gin.Engine    // HTTP路由
	staticFS fs.FS          // 静态文件系统
}

// NewCDNServer 创建CDN服务器
func NewCDNServer(cfg *config.Config, staticFS fs.FS) *CDNServer {
	// 设置为发布模式

	s := &CDNServer{
		config:   cfg,
		router:   gin.New(),
		staticFS: staticFS,
	}
	if cfg.Debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	// 注册路由
	s.setupRoutes()

	return s
}

// setupRoutes 设置路由
func (s *CDNServer) setupRoutes() {
	// 全局中间件
	s.router.Use(gin.Logger())              // 使用gin的日志中间件
	s.router.Use(middleware.CORS(s.config)) // 跨域支持

	// 创建处理器
	fileHandler := handler.NewFileHandler(s.config)

	// API路由组
	api := s.router.Group("/api/v1")
	{
		// 公开接口
		api.GET("/files", fileHandler.HandleFileList)              // 获取文件列表
		api.GET("/download/*filename", fileHandler.HandleDownload) // 下载文件，使用*通配符匹配包含路径的文件名

		// 需要管理员认证的接口
		admin := api.Group("", middleware.AdminAuth(s.config))
		{
			admin.POST("/upload", fileHandler.HandleUpload)             // 上传文件
			admin.DELETE("/delete/*filename", fileHandler.HandleDelete) // 删除文件，使用*通配符匹配包含路径的文件名
			admin.POST("/createdir", fileHandler.HandleCreateDir)       // 创建目录
		}
	}

	// 静态文件服务
	sub, err := fs.Sub(s.staticFS, "static")
	if err != nil {
		panic(fmt.Sprintf("无法加载静态文件: %v", err))
	}
	s.router.StaticFS("/static", http.FS(sub))
}

// Start 启动服务器
func (s *CDNServer) Start() error {
	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	fmt.Println("\n=== CDN服务器 ===")
	fmt.Printf("-------------------\n")
	fmt.Printf("本地访问: http://localhost:%d\n", s.config.Port)
	fmt.Printf("管理页面: http://localhost:%d/static/index.html\n", s.config.Port)
	fmt.Printf("下载地址: http://localhost:%d/api/v1/download/文件路径\n", s.config.Port)
	fmt.Printf("上传地址: http://localhost:%d/api/v1/upload\n", s.config.Port)
	fmt.Printf("删除地址: http://localhost:%d/api/v1/delete/文件路径\n", s.config.Port)
	fmt.Printf("创建目录: http://localhost:%d/api/v1/createdir\n", s.config.Port)

	fmt.Printf("-------------------\n")
	fmt.Printf("按 Ctrl+C 退出\n\n")

	// 启动HTTP服务
	return s.router.Run(addr)
}

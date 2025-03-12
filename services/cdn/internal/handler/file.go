package handler

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"server/services/cdn/internal/config"

	"github.com/gin-gonic/gin"
)

// FileHandler 文件处理器
type FileHandler struct {
	config *config.Config
}

// NewFileHandler 创建文件处理器
func NewFileHandler(cfg *config.Config) *FileHandler {
	return &FileHandler{
		config: cfg,
	}
}

// RegisterRoutes 注册所有路由
func (h *FileHandler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")

	// 需要认证的路由
	authenticated := api.Group("/")
	authenticated.Use(h.authMiddleware())
	{
		authenticated.GET("/files", h.HandleFileList)
		authenticated.POST("/upload", h.HandleUpload)
		authenticated.DELETE("/delete/*filename", h.HandleDelete)
		authenticated.POST("/createdir", h.HandleCreateDir)
	}

	// 不需要认证的路由
	api.GET("/download/*filename", h.HandleDownload)
}

// authMiddleware 身份验证中间件
func (h *FileHandler) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" || apiKey != h.config.AdminKey {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的API密钥"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// HandleDownload 处理文件下载请求
func (h *FileHandler) HandleDownload(c *gin.Context) {
	// 获取文件名（可能包含路径）
	filename := c.Param("filename")
	if filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定文件名"})
		return
	}

	// 去掉前导斜杠
	if strings.HasPrefix(filename, "/") {
		filename = filename[1:]
	}

	// URL解码文件名
	decodedFilename, err := url.QueryUnescape(filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("无效的文件名编码: %v", err)})
		return
	}

	// 记录请求信息
	fmt.Printf("下载请求: %s\n", decodedFilename)

	// 清理路径，防止目录遍历攻击
	cleanPath := filepath.Clean(decodedFilename)
	if strings.Contains(cleanPath, "..") {
		c.JSON(http.StatusForbidden, gin.H{"error": "非法的文件路径"})
		return
	}

	// 构建完整文件路径
	fullPath := filepath.Join(h.config.StorageDir, cleanPath)
	fmt.Printf("完整文件路径: %s\n", fullPath)

	// 检查文件是否存在
	fileInfo, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("文件不存在: %s", cleanPath)})
		} else if os.IsPermission(err) {
			c.JSON(http.StatusForbidden, gin.H{"error": "没有访问权限"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("检查文件失败: %v", err)})
		}
		return
	}

	// 确保是文件而不是目录
	if fileInfo.IsDir() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "所请求的路径是目录，不是文件"})
		return
	}

	// 检查文件权限
	file, err := os.Open(fullPath)
	if err != nil {
		if os.IsPermission(err) {
			c.JSON(http.StatusForbidden, gin.H{"error": "没有读取权限，请检查文件权限设置"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("读取文件失败: %v", err)})
		}
		return
	}
	file.Close()

	// 设置文件名（不包含路径）
	_, fileName := filepath.Split(cleanPath)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))

	// 设置允许跨域
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Methods", "GET, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-API-Key")

	// 记录成功信息
	fmt.Printf("提供文件下载: %s\n", fileName)

	// 提供文件下载
	c.File(fullPath)
}

// HandleFileList 处理文件列表请求
func (h *FileHandler) HandleFileList(c *gin.Context) {
	// 设置正确的Content-Type
	c.Header("Content-Type", "application/json")

	// 检查存储目录是否存在
	if _, err := os.Stat(h.config.StorageDir); os.IsNotExist(err) {
		// 如果目录不存在，创建目录并返回空列表
		if err := os.MkdirAll(h.config.StorageDir, 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "无法创建存储目录"})
			return
		}
		c.JSON(http.StatusOK, []interface{}{}) // 返回空数组
		return
	}

	// 存储文件和目录信息
	var fileList []map[string]interface{}
	var dirList []map[string]interface{}

	// 递归查找所有文件和目录
	err := filepath.Walk(h.config.StorageDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 忽略无法访问的文件/目录
		}

		// 计算相对路径
		relPath, err := filepath.Rel(h.config.StorageDir, path)
		if err != nil {
			return nil
		}

		// 跳过根目录
		if relPath == "." {
			return nil
		}

		// 使用斜杠作为URL路径分隔符
		urlPath := filepath.ToSlash(relPath)

		if info.IsDir() {
			// 处理目录，添加到目录列表
			dirObj := map[string]interface{}{
				"name":        info.Name(),
				"path":        urlPath,
				"isDirectory": true,
			}
			dirList = append(dirList, dirObj)
		} else {
			// 处理文件，但跳过隐藏文件或特殊文件
			if info.Name() == ".directory" || strings.HasPrefix(info.Name(), ".") {
				return nil
			}

			fileObj := map[string]interface{}{
				"name": info.Name(),
				"size": info.Size(),
				"url":  fmt.Sprintf("/download/%s", urlPath),
				"path": urlPath,
			}
			fileList = append(fileList, fileObj)
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("遍历文件目录失败: %v", err)})
		return
	}

	// 合并目录和文件列表
	result := append(dirList, fileList...)
	fmt.Printf("文件列表请求: 返回 %d 个目录和 %d 个文件\n", len(dirList), len(fileList))

	// 返回JSON数组
	c.JSON(http.StatusOK, result)
}

// HandleUpload 处理文件上传
func (h *FileHandler) HandleUpload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要上传的文件"})
		return
	}

	// 获取目标目录（可选参数）
	targetDir := c.PostForm("directory")
	fmt.Printf("上传请求: 文件 %s 到目录 %s\n", file.Filename, targetDir)

	// 清理路径，防止目录遍历攻击
	targetDir = filepath.Clean(targetDir)
	if strings.Contains(targetDir, "..") {
		c.JSON(http.StatusForbidden, gin.H{"error": "非法的目录路径"})
		return
	}

	// 构建完整的目标目录路径
	fullDir := h.config.StorageDir
	if targetDir != "" && targetDir != "." {
		fullDir = filepath.Join(h.config.StorageDir, targetDir)
	}
	fmt.Printf("上传目标目录: %s\n", fullDir)

	// 检查存储目录是否存在，不存在则创建
	if err := os.MkdirAll(fullDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("创建目录失败: %v", err)})
		return
	}

	// 构建完整的文件路径
	dst := filepath.Join(fullDir, file.Filename)
	fmt.Printf("上传目标文件路径: %s\n", dst)

	// 检查文件是否已存在
	if _, err := os.Stat(dst); err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("文件 %s 已存在，请重命名后再上传", file.Filename)})
		return
	}

	// 保存文件
	if err := c.SaveUploadedFile(file, dst); err != nil {
		var errMsg string
		if os.IsPermission(err) {
			errMsg = "没有写入权限，请检查目录权限设置"
		} else if os.IsExist(err) {
			errMsg = "文件已存在，请重命名后再上传"
		} else {
			errMsg = fmt.Sprintf("保存文件失败: %v", err)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": errMsg})
		return
	}

	// 计算相对路径（用于URL）
	relPath, _ := filepath.Rel(h.config.StorageDir, dst)
	urlPath := filepath.ToSlash(relPath)
	fmt.Printf("上传成功: %s, URL路径: %s\n", file.Filename, urlPath)

	c.JSON(http.StatusOK, gin.H{
		"message": "上传成功",
		"file": gin.H{
			"name": file.Filename,
			"size": file.Size,
			"path": urlPath,
			"url":  fmt.Sprintf("/download/%s", urlPath),
		},
	})
}

// HandleCreateDir 处理创建目录请求
func (h *FileHandler) HandleCreateDir(c *gin.Context) {
	// 获取目标目录
	targetDir := c.PostForm("path")
	if targetDir == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定目录路径"})
		return
	}

	// 清理路径，防止目录遍历攻击
	targetDir = filepath.Clean(targetDir)
	if strings.Contains(targetDir, "..") {
		c.JSON(http.StatusForbidden, gin.H{"error": "非法的目录路径"})
		return
	}

	// 构建完整目录路径
	fullDir := filepath.Join(h.config.StorageDir, targetDir)
	fmt.Printf("创建目录: %s\n", fullDir)

	// 创建目录
	if err := os.MkdirAll(fullDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("创建目录失败: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "目录创建成功",
		"path":    targetDir,
	})
}

// HandleDelete 处理文件或目录删除请求
func (h *FileHandler) HandleDelete(c *gin.Context) {
	// 获取文件名（可能包含路径）
	filename := c.Param("filename")
	if filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定文件或目录名"})
		return
	}

	// 去掉前导斜杠
	if strings.HasPrefix(filename, "/") {
		filename = filename[1:]
	}

	// URL解码文件名
	decodedFilename, err := url.QueryUnescape(filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("无效的文件名编码: %v", err)})
		return
	}

	fmt.Printf("删除请求: %s\n", decodedFilename)

	// 清理路径，防止目录遍历攻击
	cleanPath := filepath.Clean(decodedFilename)
	if strings.Contains(cleanPath, "..") {
		c.JSON(http.StatusForbidden, gin.H{"error": "非法的文件路径"})
		return
	}

	// 构建完整文件/目录路径
	fullPath := filepath.Join(h.config.StorageDir, cleanPath)
	fmt.Printf("删除路径: %s\n", fullPath)

	// 检查路径是否存在
	fileInfo, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("文件或目录不存在: %s", cleanPath)})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("检查路径失败: %v", err)})
		}
		return
	}

	// 判断是目录还是文件
	if fileInfo.IsDir() {
		// 递归删除目录及其内容
		err = removeDirectory(fullPath)
		if err != nil {
			if os.IsPermission(err) {
				c.JSON(http.StatusForbidden, gin.H{"error": "没有删除权限，请检查目录权限设置"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("删除目录失败: %v", err)})
			}
			return
		}
		fmt.Printf("目录已成功删除: %s\n", cleanPath)
		c.JSON(http.StatusOK, gin.H{"message": "目录删除成功"})
	} else {
		// 删除单个文件
		if err := os.Remove(fullPath); err != nil {
			if os.IsPermission(err) {
				c.JSON(http.StatusForbidden, gin.H{"error": "没有删除权限，请检查文件权限设置"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("删除文件失败: %v", err)})
			}
			return
		}
		fmt.Printf("文件已成功删除: %s\n", cleanPath)
		c.JSON(http.StatusOK, gin.H{"message": "文件删除成功"})
	}
}

// 递归删除目录及其内容
func removeDirectory(path string) error {
	// 先删除目录中的所有内容
	dirEntries, err := ioutil.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range dirEntries {
		entryPath := filepath.Join(path, entry.Name())
		if entry.IsDir() {
			// 递归删除子目录
			if err := removeDirectory(entryPath); err != nil {
				return err
			}
		} else {
			// 删除文件
			if err := os.Remove(entryPath); err != nil {
				return err
			}
		}
	}

	// 最后删除目录本身
	return os.Remove(path)
}

package handler

import (
	"io/fs"
	"net/http"

	"gale/log"

	"github.com/gin-gonic/gin"
)

// IndexHandler 首页处理器
type IndexHandler struct {
	staticFS fs.FS
}

// NewIndexHandler 创建首页处理器
func NewIndexHandler(staticFS fs.FS) *IndexHandler {
	return &IndexHandler{
		staticFS: staticFS,
	}
}

// Handle 处理首页请求
func (h *IndexHandler) Handle(c *gin.Context) {
	data, err := fs.ReadFile(h.staticFS, "index.html")
	if err != nil {
		log.Errorf("读取 index.html 失败: %v", err)
		c.String(http.StatusInternalServerError, "无法读取首页")
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}

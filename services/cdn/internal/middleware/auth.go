package middleware

import (
	"net/http"

	"server/services/cdn/internal/config"

	"github.com/gin-gonic/gin"
)

// AdminAuth 管理员认证中间件
func AdminAuth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "请提供API密钥",
			})
			c.Abort()
			return
		}

		if apiKey != cfg.AdminKey {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "认证失败",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

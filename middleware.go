package main

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// corsMiddleware CORS 中间件
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// errorHandlingMiddleware 错误处理中间件
func errorHandlingMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		logrus.Errorf("服务器内部错误: %v, path: %s", recovered, c.Request.URL.Path)

		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR",
			"服务器内部错误", recovered)
	})
}

// bearerAuthMiddleware Bearer 鉴权中间件
func bearerAuthMiddleware(token string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 未配置 token 时跳过鉴权，保持向后兼容
		if len(token) == 0 {
			c.Next()
			return
		}

		// 防御性放行 OPTIONS，避免预检请求被拦截
		if c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}

		authHeader := c.GetHeader("Authorization")
		const prefix = "Bearer "
		if !strings.HasPrefix(authHeader, prefix) {
			logrus.Warnf("[AUTH] 鉴权失败: 缺少 Bearer token, ip=%s path=%s",
				c.ClientIP(), c.Request.URL.Path)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未授权访问"})
			return
		}

		providedToken := strings.TrimSpace(authHeader[len(prefix):])
		// 使用常量时间比较防止时序攻击
		if len(providedToken) != len(token) ||
			subtle.ConstantTimeCompare([]byte(providedToken), []byte(token)) != 1 {
			logrus.Warnf("[AUTH] 鉴权失败: token 不匹配, ip=%s path=%s",
				c.ClientIP(), c.Request.URL.Path)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未授权访问"})
			return
		}

		c.Next()
	}
}

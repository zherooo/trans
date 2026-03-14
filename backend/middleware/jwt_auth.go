package middleware

import (
	"net/http"
	"strings"

	"trans/model/dto"
	"trans/service"

	"github.com/gin-gonic/gin"
)

// JWTAuth JWT 认证中间件
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 Header 获取 Token
		tokenString := c.GetHeader("Authorization")

		// 去掉 "Bearer " 前缀
		if strings.HasPrefix(tokenString, "Bearer ") {
			tokenString = strings.TrimPrefix(tokenString, "Bearer ")
		}

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, dto.Error(dto.CodeUnauthorized, "未授权"))
			c.Abort()
			return
		}

		// 解析 Token
		userID, username, err := service.ParseJWTToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, dto.Error(dto.CodeUnauthorized, "无效的 Token"))
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set("user_id", userID)
		c.Set("username", username)

		c.Next()
	}
}

// OptionalJWTAuth 可选的 JWT 认证（允许未登录访问）
func OptionalJWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")

		if strings.HasPrefix(tokenString, "Bearer ") {
			tokenString = strings.TrimPrefix(tokenString, "Bearer ")
		}

		if tokenString != "" {
			userID, username, err := service.ParseJWTToken(tokenString)
			if err == nil {
				// Token 有效，设置用户信息
				c.Set("user_id", userID)
				c.Set("username", username)
			}
		}

		c.Next()
	}
}

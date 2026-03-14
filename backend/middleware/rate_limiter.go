package middleware

import (
	"context"
	"net/http"
	"sync"
	"time"

	"trans/config"
	"trans/dao"
	"trans/model/dto"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

// RateLimiter API 限流中间件
func RateLimiter() gin.HandlerFunc {
	var mu sync.Mutex

	return func(c *gin.Context) {
		ctx := context.Background()

		// 获取客户端标识（IP 或 User ID）
		clientKey := getClientKey(c)

		// 获取限流配置
		limit := getRateLimit(c)

		// Redis Key 格式：ratelimit:{client_key}:{minute}
		redisKey := formatRateLimitKey(clientKey)

		mu.Lock()
		current, err := dao.RedisClient.Incr(ctx, redisKey).Result()
		if err != nil && err != redis.Nil {
			c.JSON(http.StatusInternalServerError, dto.Error(dto.CodeInternalError, "服务错误"))
			c.Abort()
			return
		}

		// 如果是第一次请求，设置过期时间
		if current == 1 {
			dao.RedisClient.Expire(ctx, redisKey, time.Minute)
		}
		mu.Unlock()

		// 检查是否超过限制
		if current > int64(limit) {
			c.JSON(http.StatusTooManyRequests, dto.Error(dto.CodeRateLimitExceeded, "请求过于频繁，请稍后再试"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// getClientKey 获取客户端标识
func getClientKey(c *gin.Context) string {
	// 优先使用 User ID
	if userID, exists := c.Get("user_id"); exists {
		return "user:" + string(rune(userID.(uint64)))
	}

	// 使用 IP 地址
	ip := c.ClientIP()
	return "ip:" + ip
}

// getRateLimit 获取限流阈值
func getRateLimit(c *gin.Context) int {
	// 已登录用户
	if _, exists := c.Get("user_id"); exists {
		return config.GlobalConfig.RateLimit.Authenticated
	}

	// 未登录用户
	return config.GlobalConfig.RateLimit.Anonymous
}

// formatRateLimitKey 格式化限流 Key
func formatRateLimitKey(clientKey string) string {
	minute := time.Now().Format("200601021504")
	return "ratelimit:" + clientKey + ":" + minute
}

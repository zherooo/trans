package router

import (
	"trans/controller"
	"trans/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter 配置路由
func SetupRouter() *gin.Engine {
	r := gin.Default()

	// 全局中间件
	r.Use(middleware.CORS())
	r.Use(middleware.RateLimiter())

	// 初始化控制器
	translateCtrl := controller.NewTranslateController()
	userCtrl := controller.NewUserController()

	// API 路由组
	api := r.Group("/api")
	{
		// 用户认证相关（公开访问）
		auth := api.Group("/auth")
		{
			auth.POST("/register", userCtrl.Register)
			auth.POST("/login", userCtrl.Login)
			auth.POST("/logout", userCtrl.Logout)
		}

		// 翻译相关（可选认证）
		translate := api.Group("/translate")
		translate.Use(middleware.OptionalJWTAuth())
		{
			translate.POST("", translateCtrl.Translate)
			translate.POST("/batch", translateCtrl.BatchTranslate)

			// 以下需要认证
			authRequired := translate.Group("")
			authRequired.Use(middleware.JWTAuth())
			{
				authRequired.GET("/history", translateCtrl.GetHistory)
				authRequired.DELETE("/history/:id", translateCtrl.DeleteHistory)
			}
		}

		// 用户信息（需要认证）
		api.GET("/profile", middleware.JWTAuth(), userCtrl.Profile)
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}

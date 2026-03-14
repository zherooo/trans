package main

import (
	"fmt"
	"log"
	"os"

	"trans/config"
	"trans/dao"
	"trans/router"
)

func main() {
	// 加载配置文件
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config/config.yaml"
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("加载配置失败：%v", err)
	}

	// 初始化数据库
	if err := dao.InitDB(&cfg.Database); err != nil {
		log.Fatalf("初始化数据库失败：%v", err)
	}

	// 初始化 Redis
	if err := dao.InitRedis(&cfg.Redis); err != nil {
		log.Fatalf("初始化 Redis 失败：%v", err)
	}

	// 设置 Gin 模式
	ginMode := cfg.Server.Mode
	if ginMode == "" {
		ginMode = "debug"
	}

	// 创建并启动服务器
	r := router.SetupRouter()

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("服务器启动在 %s", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("启动服务器失败：%v", err)
	}
}

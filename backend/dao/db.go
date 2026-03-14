package dao

import (
	"fmt"
	"log"

	"trans/config"
	"trans/model/entity"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB(cfg *config.DatabaseConfig) error {
	dsn := cfg.DSN()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("连接数据库失败：%w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("获取底层数据库连接失败：%w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)

	DB = db

	// 自动迁移表结构
	if err := autoMigrate(); err != nil {
		return fmt.Errorf("数据库迁移失败：%w", err)
	}

	log.Println("数据库初始化成功")
	return nil
}

// autoMigrate 自动迁移表结构
func autoMigrate() error {
	// 先检查表是否存在，如果存在则先删除（避免约束冲突）
	var tableCount int64
	if err := DB.Raw("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'users'").Scan(&tableCount).Error; err != nil {
		return err
	}

	// 如果表已存在，删除后重新创建
	if tableCount > 0 {
		if err := DB.Migrator().DropTable(&entity.User{}, &entity.TranslationHistory{}); err != nil {
			return err
		}
	}

	return DB.AutoMigrate(
		&entity.User{},
		&entity.TranslationHistory{},
	)
}

// GetDB 获取数据库实例
func GetDB() *gorm.DB {
	return DB
}

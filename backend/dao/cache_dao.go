package dao

import (
	"context"
	"fmt"
	"time"

	"trans/model/entity"

	"github.com/go-redis/redis/v8"
)

const (
	// TranslateCachePrefix 翻译缓存前缀
	TranslateCachePrefix = "translate:%s:%s:%s"
	// TranslateCacheTTL 翻译缓存过期时间
	TranslateCacheTTL = 24 * time.Hour
)

// TranslateCache 翻译缓存操作
type TranslateCache struct{}

// NewTranslateCache 创建翻译缓存实例
func NewTranslateCache() *TranslateCache {
	return &TranslateCache{}
}

// Get 获取翻译缓存
func (c *TranslateCache) Get(ctx context.Context, sourceLang, targetLang, textHash string) (string, string, error) {
	key := fmt.Sprintf(TranslateCachePrefix, sourceLang, targetLang, textHash)

	result, err := RedisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", "", nil // 缓存不存在
	}
	if err != nil {
		return "", "", err
	}

	// 简单处理：假设存储格式为 "detected_lang|translated_text"
	// 实际应该使用 JSON 序列化
	return "", result, nil
}

// Set 设置翻译缓存
func (c *TranslateCache) Set(ctx context.Context, sourceLang, targetLang, textHash, translatedText string) error {
	key := fmt.Sprintf(TranslateCachePrefix, sourceLang, targetLang, textHash)
	return RedisClient.Set(ctx, key, translatedText, TranslateCacheTTL).Err()
}

// HistoryDAO 翻译历史数据访问对象
type HistoryDAO struct{}

// NewHistoryDAO 创建历史数据访问对象
func NewHistoryDAO() *HistoryDAO {
	return &HistoryDAO{}
}

// Create 创建翻译历史记录
func (h *HistoryDAO) Create(history *entity.TranslationHistory) error {
	return DB.Create(history).Error
}

// ListByUserID 按用户 ID 获取翻译历史列表
func (h *HistoryDAO) ListByUserID(userID uint64, page, pageSize int) ([]entity.TranslationHistory, int64, error) {
	var histories []entity.TranslationHistory
	var total int64

	offset := (page - 1) * pageSize

	// 查询总数
	if err := DB.Model(&entity.TranslationHistory{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	err := DB.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&histories).Error

	return histories, total, err
}

// DeleteByID 按 ID 删除翻译历史
func (h *HistoryDAO) DeleteByID(id uint64) error {
	return DB.Delete(&entity.TranslationHistory{}, id).Error
}

// UserDAO 用户数据访问对象
type UserDAO struct{}

// NewUserDAO 创建用户数据访问对象
func NewUserDAO() *UserDAO {
	return &UserDAO{}
}

// Create 创建用户
func (u *UserDAO) Create(user *entity.User) error {
	return DB.Create(user).Error
}

// FindByUsername 按用户名查找用户
func (u *UserDAO) FindByUsername(username string) (*entity.User, error) {
	var user entity.User
	err := DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByID 按 ID 查找用户
func (u *UserDAO) FindByID(id uint64) (*entity.User, error) {
	var user entity.User
	err := DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

package entity

import (
	"time"
)

// TranslationHistory 翻译历史实体
type TranslationHistory struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID         uint64    `gorm:"not null;index:idx_user_id" json:"user_id"`
	SourceText     string    `gorm:"type:text;not null" json:"source_text"`
	TranslatedText string    `gorm:"type:text;not null" json:"translated_text"`
	SourceLang     string    `gorm:"size:10;default:auto" json:"source_lang"`
	TargetLang     string    `gorm:"size:10;not null" json:"target_lang"`
	DetectedLang   string    `gorm:"size:10" json:"detected_lang"`
	CreatedAt      time.Time `gorm:"autoCreateTime;index:idx_created_at" json:"created_at"`
}

// TableName 指定表名
func (TranslationHistory) TableName() string {
	return "translation_histories"
}

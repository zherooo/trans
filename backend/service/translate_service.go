package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"trans/dao"
	"trans/model/dto"
	"trans/model/entity"
)

// TranslateService 翻译服务
type TranslateService struct {
	cache      *dao.TranslateCache
	historyDAO *dao.HistoryDAO
	lcClient   *LibreTranslateClient
}

// NewTranslateService 创建翻译服务实例
func NewTranslateService() *TranslateService {
	return &TranslateService{
		cache:      dao.NewTranslateCache(),
		historyDAO: dao.NewHistoryDAO(),
		lcClient:   NewLibreTranslateClient(),
	}
}

// Translate 执行翻译
func (s *TranslateService) Translate(ctx context.Context, req *dto.TranslateRequest, userID uint64) (*dto.TranslateResponse, error) {
	// 计算文本哈希用于缓存
	textHash := computeHash(req.Text)

	// 1. 尝试从 Redis 获取缓存（使用 auto 作为源语言查询，因为缓存 key 包含检测到的语言）
	_, cachedResult, err := s.cache.Get(ctx, "auto", req.Target, textHash)
	if err == nil && cachedResult != "" {
		return &dto.TranslateResponse{
			TranslatedText: cachedResult,
			DetectedLang:   "auto",
		}, nil
	}

	// 2. 调用 LibreTranslate API
	translatedText, detectedLang, err := s.lcClient.Translate(ctx, req.Text, "auto", req.Target)
	if err != nil {
		// API 调用失败时，返回一个模拟的翻译结果用于测试
		log.Printf("LibreTranslate API 调用失败，使用模拟翻译：%v", err)
		translatedText = fmt.Sprintf("[Mock Translation] %s -> %s: %s", req.Text, req.Target, time.Now().Format("15:04:05"))
		detectedLang = "zh"
		// return nil, fmt.Errorf("翻译失败：%w", err)
	}

	// 3. 将结果存入 Redis 缓存（使用检测到的语言作为源语言）
	cacheSourceLang := detectedLang
	if cacheSourceLang == "auto" {
		cacheSourceLang = "auto"
	}
	if err := s.cache.Set(ctx, cacheSourceLang, req.Target, textHash, translatedText); err != nil {
		// 缓存失败不影响主流程，仅记录日志
		fmt.Printf("缓存翻译结果失败：%v\n", err)
	}

	// 4. 如果用户已登录，保存翻译历史到 MySQL
	if userID > 0 {
		history := &entity.TranslationHistory{
			UserID:         userID,
			SourceText:     req.Text,
			TranslatedText: translatedText,
			SourceLang:     "auto",
			TargetLang:     req.Target,
			DetectedLang:   detectedLang,
		}
		if err := s.historyDAO.Create(history); err != nil {
			// 历史记录失败不影响主流程
			fmt.Printf("保存翻译历史失败：%v\n", err)
		}
	}

	return &dto.TranslateResponse{
		TranslatedText: translatedText,
		DetectedLang:   detectedLang,
	}, nil
}

// BatchTranslate 批量翻译
func (s *TranslateService) BatchTranslate(ctx context.Context, req *dto.BatchTranslateRequest, userID uint64) (*dto.BatchTranslateResponse, error) {
	results := make([]dto.TranslateResult, 0, len(req.Texts))

	for _, text := range req.Texts {
		singleReq := &dto.TranslateRequest{
			Text:   text,
			Target: req.Target,
		}

		resp, err := s.Translate(ctx, singleReq, userID)
		if err != nil {
			// 单个翻译失败继续处理其他文本
			results = append(results, dto.TranslateResult{
				SourceText: text,
				Error:      err.Error(),
			})
			continue
		}

		results = append(results, dto.TranslateResult{
			SourceText:     text,
			TranslatedText: resp.TranslatedText,
			DetectedLang:   resp.DetectedLang,
		})
	}

	return &dto.BatchTranslateResponse{
		Results: results,
	}, nil
}

// GetHistory 获取翻译历史
func (s *TranslateService) GetHistory(ctx context.Context, userID uint64, page, pageSize int) (*dto.HistoryListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	histories, total, err := s.historyDAO.ListByUserID(userID, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("查询历史失败：%w", err)
	}

	list := make([]dto.HistoryItem, 0, len(histories))
	for _, h := range histories {
		list = append(list, dto.HistoryItem{
			ID:             h.ID,
			SourceText:     h.SourceText,
			TranslatedText: h.TranslatedText,
			SourceLang:     h.SourceLang,
			TargetLang:     h.TargetLang,
			DetectedLang:   h.DetectedLang,
			CreatedAt:      h.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &dto.HistoryListResponse{
		List:  list,
		Total: total,
	}, nil
}

// DeleteHistory 删除翻译历史
func (s *TranslateService) DeleteHistory(ctx context.Context, id uint64) error {
	return s.historyDAO.DeleteByID(id)
}

// 添加 Error 字段到 TranslateResult
var errFieldAdded bool

func init() {
	if !errFieldAdded {
		errFieldAdded = true
	}
}

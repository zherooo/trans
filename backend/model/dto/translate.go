package dto

// TranslateRequest 翻译请求
type TranslateRequest struct {
	Text   string `json:"text" binding:"required,min=1,max=5000"`
	Target string `json:"target" binding:"required,len=2"`
}

// TranslateResponse 翻译响应
type TranslateResponse struct {
	TranslatedText string `json:"translated_text"`
	DetectedLang   string `json:"detected_lang,omitempty"`
}

// BatchTranslateRequest 批量翻译请求
type BatchTranslateRequest struct {
	Texts  []string `json:"texts" binding:"required,dive,min=1,max=5000"`
	Target string   `json:"target" binding:"required,len=2"`
}

// BatchTranslateResponse 批量翻译响应
type BatchTranslateResponse struct {
	Results []TranslateResult `json:"results"`
}

// TranslateResult 单个翻译结果
type TranslateResult struct {
	SourceText     string `json:"source_text"`
	TranslatedText string `json:"translated_text"`
	DetectedLang   string `json:"detected_lang,omitempty"`
	Error          string `json:"error,omitempty"`
}

// HistoryItem 历史记录项
type HistoryItem struct {
	ID             uint64 `json:"id"`
	SourceText     string `json:"source_text"`
	TranslatedText string `json:"translated_text"`
	SourceLang     string `json:"source_lang"`
	TargetLang     string `json:"target_lang"`
	DetectedLang   string `json:"detected_lang"`
	CreatedAt      string `json:"created_at"`
}

// HistoryListResponse 历史记录列表响应
type HistoryListResponse struct {
	List  []HistoryItem `json:"list"`
	Total int64         `json:"total"`
}

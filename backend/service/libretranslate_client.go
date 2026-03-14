package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

// LibreTranslateClient MyMemory API 客户端
// 注意：虽然结构体名称是 LibreTranslateClient，但实际调用的是 MyMemory API
// 保持这个名称是为了向后兼容
type LibreTranslateClient struct {
	baseURL    string
	httpClient *http.Client
}

// MyMemoryResponse MyMemory API 响应体
// 注意：responseStatus 可能是 int 或 string，所以使用 interface{}
type MyMemoryResponse struct {
	ResponseData struct {
		TranslatedText string      `json:"translatedText"`
		Match          interface{} `json:"match"` // 可能是 int 或 float64
	} `json:"responseData"`
	QuotaFinished   *bool       `json:"quotaFinished"`
	MtLangSupported interface{} `json:"mtLangSupported"`
	ResponseDetails string      `json:"responseDetails"`
	ResponseStatus  interface{} `json:"responseStatus"` // 可能是 int 或 string
	ResponderID     interface{} `json:"responderId"`
	ExceptionCode   interface{} `json:"exception_code"`
	Matches         interface{} `json:"matches"` // 可能是数组或空字符串
}

// NewLibreTranslateClient 创建 MyMemory API 客户端
func NewLibreTranslateClient() *LibreTranslateClient {
	return &LibreTranslateClient{
		baseURL: "https://api.mymemory.translated.net",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Translate 调用 MyMemory API 进行翻译
// MyMemory API 使用 GET 请求：https://api.mymemory.translated.net/get?q=文本&langpair=源语言 | 目标语言
func (c *LibreTranslateClient) Translate(ctx context.Context, text, source, target string) (string, string, error) {
	// MyMemory API 不支持 auto，需要先检测语言
	detectedLang := source
	if source == "auto" {
		detectedLang = detectLanguage(text)
	}

	// 构建 MyMemory API URL
	// langpair 格式：zh|en
	langPair := fmt.Sprintf("%s|%s", detectedLang, target)
	apiURL := fmt.Sprintf("%s/get?q=%s&langpair=%s",
		c.baseURL,
		url.QueryEscape(text),
		langPair)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return "", "", fmt.Errorf("创建请求失败：%w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("调用 MyMemory API 失败：%v, URL: %s, Text: %s", err, apiURL, text)
		return "", "", fmt.Errorf("调用翻译 API 失败：%w，请检查网络连接", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("MyMemory API 返回错误状态码：%d, 响应：%s, 请求文本：%s", resp.StatusCode, string(body), text)
		return "", "", fmt.Errorf("翻译 API 返回错误状态码：%d", resp.StatusCode)
	}

	var myResp MyMemoryResponse
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("读取响应失败：%w", err)
	}

	log.Printf("MyMemory API 原始响应字节：%s", string(body))

	if err := json.Unmarshal(body, &myResp); err != nil {
		log.Printf("JSON 解析错误：%v, 原始响应：%s", err, string(body))
		return "", "", fmt.Errorf("解析响应失败：%w", err)
	}

	log.Printf("MyMemory API 解析后的响应：%+v", myResp)

	// 检查响应状态
	var status int
	switch v := myResp.ResponseStatus.(type) {
	case int:
		status = v
	case float64:
		status = int(v)
	case string:
		// 如果是字符串，尝试解析
		if v == "200" || v == "OK" {
			status = 200
		} else {
			return "", "", fmt.Errorf("翻译失败：%s", myResp.ResponseDetails)
		}
	default:
		// 如果没有 responseStatus 但有 translatedText，也认为是成功的
		if myResp.ResponseData.TranslatedText != "" {
			status = 200
		} else {
			return "", "", fmt.Errorf("翻译失败：无效的响应格式")
		}
	}

	if status != 200 {
		return "", "", fmt.Errorf("翻译失败：%s", myResp.ResponseDetails)
	}

	translatedText := myResp.ResponseData.TranslatedText

	return translatedText, detectedLang, nil
}

// detectLanguage 简单的语言检测函数
func detectLanguage(text string) string {
	// 统计中文字符数量
	chineseCount := 0
	totalCount := 0

	for _, r := range text {
		if r >= '\u4e00' && r <= '\u9fff' {
			chineseCount++
		}
		if r > 127 {
			totalCount++
		}
	}

	// 如果中文字符占比超过 30%，认为是中文
	if totalCount > 0 && float64(chineseCount)/float64(totalCount) > 0.3 {
		return "zh"
	}

	// 检查是否包含日文假名
	for _, r := range text {
		if (r >= '\u3040' && r <= '\u309f') || (r >= '\u30a0' && r <= '\u30ff') {
			return "ja"
		}
	}

	// 检查是否包含韩文
	for _, r := range text {
		if r >= '\uac00' && r <= '\ud7af' {
			return "ko"
		}
	}

	// 默认返回英文
	return "en"
}

// containsChinese 检查字符串是否包含中文
func containsChinese(s string) bool {
	for _, r := range s {
		if r >= '\u4e00' && r <= '\u9fff' {
			return true
		}
	}
	return false
}

// computeHash 计算文本的 MD5 哈希
func computeHash(text string) string {
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}

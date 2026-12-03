package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.deepseek.com"
	defaultModel   = "deepseek-flash"
)

// Client is a minimal OpenAI-compatible DeepSeek chat client.
type Client struct {
	APIKey     string
	BaseURL    string
	Model      string
	HTTPClient *http.Client
}

func NewDeepSeekClient(apiKey string) *Client {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("DEEPSEEK_BASE_URL")), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	model := strings.TrimSpace(os.Getenv("DEEPSEEK_MODEL"))
	if model == "" {
		model = defaultModel
	}
	return &Client{
		APIKey:  strings.TrimSpace(apiKey),
		BaseURL: baseURL,
		Model:   model,
		HTTPClient: &http.Client{
			Timeout: 90 * time.Second,
		},
	}
}

type chatMessage struct {
	Role             string `json:"role"`
	Content          string `json:"content"`
	ReasoningContent string `json:"reasoning_content,omitempty"`
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
	MaxTokens   int           `json:"max_tokens"`
	Stream      bool          `json:"stream"`
}

type chatResponse struct {
	Choices []struct {
		Message      chatMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Chat sends one independent system+user request and returns the reply text.
func (c *Client) Chat(ctx context.Context, systemPrompt, userPrompt string, maxTokens int, temperature float64) (string, error) {
	if c == nil || strings.TrimSpace(c.APIKey) == "" {
		return "", errors.New("DeepSeek API Key 未配置")
	}
	if maxTokens <= 0 {
		maxTokens = 1024
	}
	body, err := json.Marshal(chatRequest{
		Model: c.Model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature: temperature,
		MaxTokens:   maxTokens,
		Stream:      false,
	})
	if err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+c.APIKey)

	response, err := c.HTTPClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("请求 DeepSeek 失败: %w", err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if err != nil {
		return "", err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var parsed chatResponse
		_ = json.Unmarshal(raw, &parsed)
		message := strings.TrimSpace(string(raw))
		if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
			message = parsed.Error.Message
		}
		if len(message) > 500 {
			message = message[:500]
		}
		return "", fmt.Errorf("DeepSeek 返回错误(%d): %s", response.StatusCode, message)
	}
	var parsed chatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("解析 DeepSeek 响应失败: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("DeepSeek 未返回内容")
	}
	choice := parsed.Choices[0]
	if choice.FinishReason == "length" {
		return "", errors.New("DeepSeek 输出被截断（max_tokens 不足），请调大该字段的 MaxTokens 或缩短输入")
	}
	content := strings.TrimSpace(choice.Message.Content)
	if content == "" {
		if strings.TrimSpace(choice.Message.ReasoningContent) != "" {
			return "", errors.New("DeepSeek 只返回了推理内容，没有返回最终正文；请调大 MaxTokens，或将 DEEPSEEK_MODEL 换成非推理模型")
		}
		return "", fmt.Errorf("DeepSeek 返回内容为空（finish_reason=%s）", choice.FinishReason)
	}
	return content, nil
}

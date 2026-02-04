package ai

import (
	"context"
	"daily/stock/internal/config"
)

// AIClient AI客户端接口
type AIClient interface {
	// Chat 发送对话请求
	Chat(ctx context.Context, messages []Message) (*Response, error)
	// GetAdvice 获取投资建议
	GetAdvice(ctx context.Context, data *PortfolioData) (*AdviceResponse, error)
}

// Message 消息结构
type Message struct {
	Role    string `json:"role"`    // system/user/assistant
	Content string `json:"content"`
}

// Response AI响应结构
type Response struct {
	Content string  `json:"content"`
	Usage   *Usage `json:"usage,omitempty"`
}

// Usage token使用情况
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// NewClient 创建AI客户端
func NewClient(cfg *config.AIConfig) (AIClient, error) {
	// 目前只支持 Mock 客户端
	// 后续可以扩展支持 OpenAI, Doubao, Qwen 等
	return NewMockClient(), nil
}

// MockClient 模拟客户端 (用于测试)
type MockClient struct{}

// NewMockClient 创建模拟客户端
func NewMockClient() *MockClient {
	return &MockClient{}
}

// Chat 模拟对话
func (c *MockClient) Chat(ctx context.Context, messages []Message) (*Response, error) {
	return &Response{
		Content: "这是一个模拟的AI响应。实际使用时请配置真实的AI提供商。",
		Usage: &Usage{
			PromptTokens:     100,
			CompletionTokens: 50,
			TotalTokens:      150,
		},
	}, nil
}

// GetAdvice 模拟获取投资建议
func (c *MockClient) GetAdvice(ctx context.Context, data *PortfolioData) (*AdviceResponse, error) {
	return &AdviceResponse{
		Summary:        "您的投资组合整体表现良好，持仓较为分散。",
		RiskAssessment: "中等风险",
		Suggestions: []string{
			"建议适当增加债券型基金配置以降低波动",
			"可以考虑定期定额投资指数型基金",
			"保持现有配置，定期复盘调整",
		},
		Reasoning: "基于您当前的持仓结构和市场表现，这是一个平衡的组合配置。建议关注风险控制和长期收益。",
	}, nil
}

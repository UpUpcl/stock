package ai

import (
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	// SystemPrompt 系统提示词
	SystemPrompt = `你是一位专业的基金投资顾问，擅长分析基金投资组合并提供合理建议。
请基于用户的持仓数据，提供专业、客观的投资建议。
注意：
1. 不要推荐具体的基金代码
2. 关注风险控制和资产配置
3. 建议要有理有据
4. 语气友好专业`
)

// BuildAdvicePrompt 构建投资建议提示词
func BuildAdvicePrompt(data *PortfolioData) string {
	var sb strings.Builder

	sb.WriteString("请分析以下投资组合，并提供投资建议：\n\n")
	sb.WriteString(fmt.Sprintf("用户持仓信息：\n"))
	sb.WriteString(fmt.Sprintf("- 总资产：%.2f 元\n", data.TotalValue.InexactFloat64()))
	sb.WriteString(fmt.Sprintf("- 总成本：%.2f 元\n", data.TotalCost.InexactFloat64()))
	sb.WriteString(fmt.Sprintf("- 累计收益：%.2f 元 (%.2f%%)\n",
		data.TotalProfit.InexactFloat64(),
		data.TotalProfitRate.InexactFloat64()))
	sb.WriteString(fmt.Sprintf("- 持仓数量：%d 只\n\n", len(data.Positions)))

	sb.WriteString("持仓明细：\n")
	for i, pos := range data.Positions {
		sb.WriteString(fmt.Sprintf("%d. %s (%s)\n", i+1, pos.FundName, pos.FundCode))
		sb.WriteString(fmt.Sprintf("   类型：%s\n", pos.FundType))
		sb.WriteString(fmt.Sprintf("   份额：%.2f\n", pos.Units.InexactFloat64()))
		sb.WriteString(fmt.Sprintf("   成本：%.2f 元\n", pos.CostAmount.InexactFloat64()))
		sb.WriteString(fmt.Sprintf("   现值：%.2f 元\n", pos.CurrentValue.InexactFloat64()))
		sb.WriteString(fmt.Sprintf("   收益：%.2f 元 (%.2f%%)\n",
			pos.ProfitLoss.InexactFloat64(),
			pos.ProfitRate.InexactFloat64()))
		sb.WriteString(fmt.Sprintf("   今日涨跌：%.2f%%\n\n", pos.DayGrowth.InexactFloat64()))
	}

	sb.WriteString("类型分布：\n")
	for _, dist := range data.FundTypes {
		sb.WriteString(fmt.Sprintf("- %s：%.2f 元 (%.2f%%)\n",
			dist.Type,
			dist.Amount.InexactFloat64(),
			dist.Ratio.InexactFloat64()))
	}
	sb.WriteString("\n")

	sb.WriteString("请从以下几个方面提供建议：\n")
	sb.WriteString("1. 整体风险评估\n")
	sb.WriteString("2. 资产配置合理性\n")
	sb.WriteString("3. 需要注意的风险点\n")
	sb.WriteString("4. 具体的调整建议\n")

	return sb.String()
}

// BuildChatPrompt 构建对话提示词
func BuildChatPrompt(userMessage string, contextData *PortfolioData) string {
	var sb strings.Builder

	sb.WriteString("用户提问：\n")
	sb.WriteString(userMessage)
	sb.WriteString("\n\n")

	if contextData != nil {
		sb.WriteString("用户持仓背景：\n")
		sb.WriteString(fmt.Sprintf("- 总资产：%.2f 元\n", contextData.TotalValue.InexactFloat64()))
		sb.WriteString(fmt.Sprintf("- 累计收益：%.2f 元 (%.2f%%)\n",
			contextData.TotalProfit.InexactFloat64(),
			contextData.TotalProfitRate.InexactFloat64()))
		sb.WriteString(fmt.Sprintf("- 持仓数量：%d 只\n", len(contextData.Positions)))
	}

	return sb.String()
}

// ParseAdviceResponse 解析AI响应为结构化建议
func ParseAdviceResponse(content string) *AdviceResponse {
	// 简单的解析逻辑，实际使用时可以根据AI返回格式进行更精确的解析
	lines := strings.Split(content, "\n")

	response := &AdviceResponse{
		Summary:     content[:min(len(content), 100)] + "...",
		Suggestions: []string{},
	}

	// 提取建议项
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "•") {
			suggestion := strings.TrimPrefix(strings.TrimPrefix(line, "-"), "•")
			suggestion = strings.TrimSpace(suggestion)
			if suggestion != "" {
				response.Suggestions = append(response.Suggestions, suggestion)
			}
		}
	}

	// 如果没有提取到建议，使用整个内容
	if len(response.Suggestions) == 0 {
		response.Suggestions = append(response.Suggestions, content)
	}

	return response
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// PortfolioData 持仓数据（用于AI分析）
type PortfolioData struct {
	UserID          int64              `json:"user_id"`
	Positions       []PositionSummary  `json:"positions"`
	TotalValue      decimal.Decimal    `json:"total_value"`
	TotalCost       decimal.Decimal    `json:"total_cost"`
	TotalProfit     decimal.Decimal    `json:"total_profit"`
	TotalProfitRate decimal.Decimal   `json:"total_profit_rate"`
	FundTypes       []TypeDistribution `json:"fund_types"`
	RiskLevel       string             `json:"risk_level"`
}

// PositionSummary 持仓摘要
type PositionSummary struct {
	FundCode      string          `json:"fund_code"`
	FundName      string          `json:"fund_name"`
	FundType      string          `json:"fund_type"`
	Units         decimal.Decimal `json:"units"`
	CostAmount    decimal.Decimal `json:"cost_amount"`
	CurrentValue  decimal.Decimal `json:"current_value"`
	ProfitLoss    decimal.Decimal `json:"profit_loss"`
	ProfitRate    decimal.Decimal `json:"profit_rate"`
	DayGrowth     decimal.Decimal `json:"day_growth"`
}

// TypeDistribution 类型分布
type TypeDistribution struct {
	Type   string          `json:"type"`
	Amount decimal.Decimal `json:"amount"`
	Ratio  decimal.Decimal `json:"ratio"`
}

// AdviceResponse 投资建议响应
type AdviceResponse struct {
	Summary        string   `json:"summary"`         // 总结
	RiskAssessment string   `json:"risk_assessment"` // 风险评估
	Suggestions    []string `json:"suggestions"`     // 具体建议
	Reasoning      string   `json:"reasoning"`       // 推理过程
}

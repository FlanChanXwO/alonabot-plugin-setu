package fortune

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

// noInput 表示工具不需要参数，SDK 据此生成空对象 Schema。
type noInput struct{}

type toolResult struct {
	Status           string `json:"status"`
	AcceptedMessages int    `json:"accepted_messages"`
	Stars            int    `json:"stars"`
	Theme            string `json:"theme"`
}

type refreshToolResult struct {
	RefreshedRecords int64 `json:"refreshed_records"`
}

// handleTool 发送今日运势，返回发送状态、星级和主题。
func (s *service) handleTool(ctx *sdk.ToolContext, _ noInput) (toolResult, error) {
	sent, drawn, err := s.deliver(ctx, "")
	result := toolResult{Status: "failed", Stars: drawn.card.Stars, Theme: drawn.theme}
	if sent != nil {
		result.AcceptedMessages = len(sent.PlatformMessageIDs)
		switch sent.Status {
		case message.SendAccepted:
			result.Status = "sent"
		case message.SendPartial:
			result.Status = "partial"
		case message.SendUnknown:
			result.Status = "unknown"
		}
	}
	return result, err
}

// handleRefreshTool 刷新本人的运势，权限与聊天命令相同。
func (s *service) handleRefreshTool(ctx *sdk.ToolContext, _ noInput) (refreshToolResult, error) {
	count, err := s.refreshOne(ctx, ctx.User())
	return refreshToolResult{count}, err
}

// handleRefreshGroupTool 刷新当前群今天的运势。
func (s *service) handleRefreshGroupTool(ctx *sdk.ToolContext, _ noInput) (refreshToolResult, error) {
	count, err := s.refreshGroup(ctx)
	return refreshToolResult{count}, err
}

// handleRefreshAllTool 刷新全局今天的运势。
func (s *service) handleRefreshAllTool(ctx *sdk.ToolContext, _ noInput) (refreshToolResult, error) {
	count, err := s.refreshEveryone(ctx)
	return refreshToolResult{count}, err
}

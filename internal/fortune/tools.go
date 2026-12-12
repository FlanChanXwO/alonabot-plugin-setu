package fortune

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

// fortuneInput 声明无需参数的运势工具输入，供 SDK 生成对象 Schema。
type fortuneInput struct{}

type fortuneResult struct {
	Status           string `json:"status"`
	AcceptedMessages int    `json:"accepted_messages"`
	Stars            int    `json:"stars"`
	Theme            string `json:"theme"`
}

type refreshResult struct {
	RefreshedRecords int64 `json:"refreshed_records"`
}

// getTool 将今日运势发送结果、星级和主题返回给调用的 Agent。
func (service *service) getTool(ctx *sdk.ToolContext, _ fortuneInput) (fortuneResult, error) {
	sent, card, theme, err := service.deliver(ctx, ctx.User())
	result := fortuneResult{Status: "failed", Stars: card.Stars, Theme: theme}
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

// refreshUserTool 按已确认请求刷新本人运势，沿用聊天入口的权限。
func (service *service) refreshUserTool(ctx *sdk.ToolContext, _ fortuneInput) (refreshResult, error) {
	count, err := service.refresh(ctx, "user", "")
	return refreshResult{RefreshedRecords: count}, err
}

// refreshGroupTool 按已确认请求刷新当前群，业务层检查可信群身份与管理员权限。
func (service *service) refreshGroupTool(ctx *sdk.ToolContext, _ fortuneInput) (refreshResult, error) {
	count, err := service.refresh(ctx, "group", "")
	return refreshResult{RefreshedRecords: count}, err
}

// refreshAllTool 按已确认请求刷新全局今天的运势，业务层检查 Core 管理员权限。
func (service *service) refreshAllTool(ctx *sdk.ToolContext, _ fortuneInput) (refreshResult, error) {
	count, err := service.refresh(ctx, "all", "")
	return refreshResult{RefreshedRecords: count}, err
}

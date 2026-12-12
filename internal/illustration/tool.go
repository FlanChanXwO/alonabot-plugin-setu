package illustration

import (
	"errors"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

type pictureToolInput struct {
	Count *int     `json:"count,omitempty" jsonschema:"Number of pictures; defaults to one."`
	Tags  []string `json:"tags,omitempty" jsonschema:"Search tags. A standalone r18 requests adult pictures if this conversation allows them."`
}

type pictureToolResult struct {
	Status           string `json:"status"`
	AcceptedMessages int    `json:"accepted_messages"`
}

// handleTool 校验工具调用的会话目标，返回发送状态、确认数量和原始错误。
func (service *handler) handleTool(ctx *sdk.ToolContext, input pictureToolInput) (pictureToolResult, error) {
	if ctx.Session() == "" {
		return pictureToolResult{Status: "failed"}, errcode.FailedPrecondition.New("picture tool requires a current conversation")
	}
	count := 1
	if input.Count != nil {
		count = *input.Count
	}
	sent, err := service.deliver(ctx, parseRequest(count, input.Tags))
	result := pictureToolResult{Status: "failed"}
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
	var inputError *requestError
	if errors.As(err, &inputError) {
		return result, errcode.InvalidArgument.New(inputError.Error())
	}
	return result, err
}

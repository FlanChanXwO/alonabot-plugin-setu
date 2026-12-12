package fortune

import (
	"errors"
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

// displayName 读取经过 User 权限门禁的用户显示名，省略时沿用可信用户 ID。
func displayName(ctx *sdk.CommandContext) string {
	name := ctx.Event().Actor.DisplayName
	if name == "" {
		name = ctx.User()
	}
	return name
}

// notify 回复本地化业务失败并保留原因与通知错误。
func notify(ctx interface {
	T(string, ...any) string
	Reply(string, ...message.Segment) error
}, err error) error {
	var failure *fortuneFailure
	text := ctx.T("fortune.failed", "reason", err.Error())
	if errors.As(err, &failure) {
		text = ctx.T(failure.key)
	}
	replyErr := ctx.Reply(text)
	if replyErr != nil {
		return errors.Join(err, fmt.Errorf("send fortune failure notice: %w", replyErr))
	}
	return err
}

// command 发送当前用户今日运势，已确认发送的失败保留原始回执。
func (service *service) command(ctx *sdk.CommandContext) error {
	sent, _, _, err := service.deliver(ctx, displayName(ctx))
	if err == nil || ctx.Err() != nil || sent != nil && sent.Status == message.SendAccepted {
		return err
	}
	return notify(ctx, err)
}

// phrase 处理未被命令消费的今日运势短语，保持一次消息只发送一张卡片。
func (service *service) phrase(ctx *sdk.RegexContext) error {
	name := ctx.Event().Actor.DisplayName
	if name == "" {
		name = ctx.User()
	}
	sent, _, _, err := service.deliver(ctx, name)
	if err == nil || ctx.Err() != nil || sent != nil && sent.Status == message.SendAccepted {
		return err
	}
	return notify(ctx, err)
}

// refreshCommand 刷新自己或消息中明确提及的一位用户，权限由业务入口统一检查。
func (service *service) refreshCommand(ctx *sdk.CommandContext) error {
	var target string
	for _, segment := range ctx.Event().Payload.(*message.CreatedPayload).Chain {
		if mention, ok := segment.(message.MentionSegment); ok {
			if mention.ExternalUserID == ctx.Event().AccountID {
				continue
			}
			if target != "" {
				return notify(ctx, errcode.InvalidArgument.New("mention only one user to refresh"))
			}
			target = message.UID(ctx.Event().AdapterID, mention.ExternalUserID)
		}
	}
	count, err := service.refresh(ctx, "user", target)
	if err != nil {
		return notify(ctx, err)
	}
	return ctx.Reply(ctx.T("fortune.refreshed", "count", count))
}

// refreshGroupCommand 清理当前群今天的运势，下次查看时重新抽取。
func (service *service) refreshGroupCommand(ctx *sdk.CommandContext) error {
	count, err := service.refresh(ctx, "group", "")
	if err != nil {
		return notify(ctx, err)
	}
	return ctx.Reply(ctx.T("fortune.refreshed", "count", count))
}

// refreshAllCommand 清理全局今天的运势，下次查看时重新抽取。
func (service *service) refreshAllCommand(ctx *sdk.CommandContext) error {
	count, err := service.refresh(ctx, "all", "")
	if err != nil {
		return notify(ctx, err)
	}
	return ctx.Reply(ctx.T("fortune.refreshed", "count", count))
}

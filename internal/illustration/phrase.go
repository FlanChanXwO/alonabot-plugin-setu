package illustration

import (
	"errors"
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

const (
	trigger = `^/?来[\s\p{Zs}]*(-?[0-9]+|[零〇一二两三四五六七八九十]+)?[\s\p{Zs}]*[份个张点](.*?)(?:福利|色|瑟|涩|塞)图(?:[\s\p{Zs}]+((?i:r18)))?$`
)

// handlePhrase 解析取图短语，按会话策略发送图片，并保留业务失败及通知错误。
func (service *handler) handlePhrase(ctx *sdk.RegexContext) error {
	count, tags, rating := ctx.Match()[1], ctx.Match()[2], ctx.Match()[3]
	request := parseRequest(parseCount(count), append(SplitTags(tags), rating))
	result, err := service.deliver(ctx, request)
	var inputError *requestError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &inputError):
		return ctx.Reply(inputError.localized(ctx))
	case ctx.Err() != nil || (result != nil && result.Status == message.SendAccepted):
		return err
	default:
		if replyErr := ctx.Reply(ctx.T("setu.send_failed")); replyErr != nil {
			return errors.Join(err, fmt.Errorf("send failure notice: %w", replyErr))
		}
		return err
	}
}

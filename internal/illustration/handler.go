// Package illustration 响应取图短语和图片工具，按会话配置决定数量与分级。
package illustration

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/permission/caller"
	"github.com/AlonaBot/AlonaBot/sdk/platform"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/delivery"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/gallery"
)

const trigger = `^/?来[\s\p{Zs}]*(-?[0-9]+|[零〇一二两三四五六七八九十]+)?[\s\p{Zs}]*[份个张点](.*?)(?:福利|色|瑟|涩|塞)图(?:[\s\p{Zs}]+((?i:r18)))?$`

type handler struct{ gallery *gallery.Client }

// conversation 是短语和工具上下文共有的会话能力。
type conversation interface {
	context.Context
	Config() config.Config
	Adapter() (*platform.Client, error)
	Send(message.Content, ...send.Options) (*message.SendResult, error)
}

// Register 登记取图短语，以及只允许 agentID 调用的图片工具。
func Register(plugin *sdk.Plugin, client *gallery.Client, agentID string) {
	h := &handler{gallery: client}
	plugin.Regex(trigger).ID("setu").Permission(permission.Anyone).Handle(h.handlePhrase)
	plugin.Tool("get_setu_image").
		Permission(caller.ID(agentID)).
		Description("Fetch and send random illustrations to the current conversation.").DefaultPolicy(tool.DefaultAllow).
		Effect(tool.Write).
		Handle(h.handleTool)
}

// handlePhrase 解析取图短语，按会话配置发送图片，并保留业务失败及通知错误。
func (h *handler) handlePhrase(ctx *sdk.RegexContext) error {
	count, tags, rating := ctx.Match()[1], ctx.Match()[2], ctx.Match()[3]
	request := parseRequest(parseCount(count), append(gallery.SplitTags(tags), rating))
	result, err := h.deliver(ctx, request)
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

// deliver 按会话配置取图并发送，数量、分级和撤回配置都在访问图源前校验。
func (h *handler) deliver(ctx conversation, request gallery.Request) (*message.SendResult, error) {
	values := ctx.Config()
	request, err := resolve(request, values)
	if err != nil {
		return nil, err
	}
	delay, err := delivery.RevokeDelay(values.String("auto_revoke_scope"), values.Int("auto_revoke_delay"), request.Adult)
	if err != nil {
		return nil, err
	}
	adapter, err := ctx.Adapter()
	if err != nil {
		return nil, fmt.Errorf("resolve destination adapter: %w", err)
	}

	images, err := h.gallery.Fetch(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("collect pictures: %w", err)
	}
	return delivery.Send(ctx, images, delivery.Options{
		AdapterID: adapter.AdapterID(), ForwardMode: values.String("forward_mode"), RevokeAfter: delay,
	})
}

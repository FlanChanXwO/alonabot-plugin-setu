package illustration

import (
	"context"
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/platform"
	"github.com/AlonaBot/AlonaBot/sdk/send"

	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/delivery"
)

type handler struct{ source *Source }

type conversation interface {
	context.Context
	Config() config.Config
	Adapter() (*platform.Client, error)
	Send(message.Content, ...send.Options) (*message.SendResult, error)
}

// deliver 在取图前解析会话策略，收集整批插画后交给统一发送流程。
func (service *handler) deliver(ctx conversation, request Request) (*message.SendResult, error) {
	// 1. 先校验数量、分级、撤回配置和目标，保留原有取图前检查顺序。
	values := ctx.Config()
	request, err := request.resolve(values)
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

	// 2. 整批图片收集成功后才发送，沿用补缺额与共享下载队列。
	images, err := service.source.Fetch(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("collect pictures: %w", err)
	}
	return delivery.SendImages(ctx, images, delivery.Options{AdapterID: adapter.AdapterID(), ForwardMode: values.String("forward_mode"), RevokeAfter: delay})
}

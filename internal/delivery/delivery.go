// Package delivery 上传图片、组织发送形式并为确认回执登记撤回。
package delivery

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
)

// Image 保留已校验的图片字节和媒体类型，交给 SDK 上传。
type Image struct {
	Content []byte
	MIME    string
}

// Options 指定已经解析的目标适配器、发送形式与撤回时间。
type Options struct {
	AdapterID   string
	ForwardMode string
	RevokeAfter time.Duration
}

// Context 提供一次发送需要的活跃上下文与当前会话发送入口。
type Context interface {
	context.Context
	Send(message.Content, ...send.Options) (*message.SendResult, error)
}

// Register 登记现有撤回任务，保持持久任务名称和负载格式。
func Register(plugin *sdk.Plugin) {
	plugin.OnTask(revokePictures).Handle(revokeSentPictures)
}

// SendImages 上传整批图片并发送；部分发送失败时仍为确认回执登记撤回。
func SendImages(ctx Context, images []Image, options Options) (*message.SendResult, error) {
	// 1. 先上传整批图片，避免内联图片合计超过 SDK 帧限制。
	chain := make(message.Chain, 0, len(images))
	for _, image := range images {
		ref, err := media.Upload(ctx, bytes.NewReader(image.Content), image.MIME)
		if err != nil {
			return nil, fmt.Errorf("upload picture: %w", err)
		}
		chain = append(chain, message.Image(ref.Source()))
	}
	if options.AdapterID == "onebot11" && (options.ForwardMode == "always" || options.ForwardMode == "multi" && len(images) > 1) {
		nodes := make([]message.ForwardItem, 0, len(images))
		for _, segment := range chain {
			nodes = append(nodes, message.ForwardItem{Chain: message.Chain{segment}})
		}
		chain = message.Chain{message.ForwardSegment{Items: nodes}}
	}

	// 2. 有回执的消息进入持久撤回任务，发送和调度错误一起返回。
	result, sendErr := ctx.Send(chain)
	revokeErr := scheduleRevoke(ctx, result, options.RevokeAfter)
	if sendErr != nil {
		sendErr = fmt.Errorf("send pictures: %w", sendErr)
	}
	return result, errors.Join(sendErr, revokeErr)
}

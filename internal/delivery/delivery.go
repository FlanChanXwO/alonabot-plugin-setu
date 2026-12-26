// Package delivery 上传图片、组织发送形式并为确认回执登记撤回。
package delivery

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
)

// Options 指定目标适配器、发送形式与撤回时间，RevokeAfter 为 0 时不撤回。
type Options struct {
	AdapterID   string
	ForwardMode string
	RevokeAfter time.Duration
}

// Conversation 提供当前会话的上下文与发送入口。
type Conversation interface {
	context.Context
	Send(message.Content, ...send.Options) (*message.SendResult, error)
}

// Register 登记撤回任务，任务名称和负载已随旧版本持久化，不能更改。
func Register(plugin *sdk.Plugin) {
	plugin.OnTask(revokePictures).Handle(revoke)
}

// Send 上传整批图片并发送；部分发送失败时仍为确认回执登记撤回。
func Send(ctx Conversation, images [][]byte, options Options) (*message.SendResult, error) {
	// 1. 先上传整批图片，避免内联图片合计超过 SDK 帧限制。
	chain := make(message.Chain, 0, len(images))
	for _, image := range images {
		ref, err := media.Upload(ctx, bytes.NewReader(image), http.DetectContentType(image))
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

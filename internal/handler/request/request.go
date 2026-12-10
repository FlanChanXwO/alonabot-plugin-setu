// Package request 处理取图短语，并将原图上传为受管消息。
package request

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/pictures"
)

const failureReply = "这次没能发出色图，请稍后再试。"

// Handler 持有本插件实例复用的图源，处理取图请求。
type Handler struct {
	source *pictures.Source // 当前插件独享，并在各次请求间共享并发额度。
}

// New 创建当前插件实例的取图处理器。
//
// 返回：持有独立下载队列的处理器。
func New() *Handler { return &Handler{source: pictures.New()} }

type config struct {
	forwardMode string
	maxPictures int
}

// useForward 根据平台和配置选择发送形式。
//
// 参数：
//   - adapterID：本次事件的平台标识，不是账号实例名。
//   - count：本次发送的图片数。
//
// 返回：仅 OneBot 11 满足所选合并转发条件时为 true。
func (settings config) useForward(adapterID string, count int) bool {
	return adapterID == "onebot11" &&
		(settings.forwardMode == "always" || settings.forwardMode == "multi" && count > 1)
}

// Send 读取正则中的数量，按当前配置发送原图或提示。
//
// 参数：
//   - ctx：本次正则调用，包含匹配结果、插件配置和发送目标。
//
// 返回：处理成功时为 nil；发送失败时返回原始错误，若提示也失败则保留两个错误。
func (h *Handler) Send(ctx *sdk.RegexContext) error {
	values := ctx.Config()
	settings := config{forwardMode: values.String("forward_mode"), maxPictures: int(values.Int("max_pictures"))}
	count := parseCount(ctx.Match()[1])
	if count < 1 || count > settings.maxPictures {
		return ctx.Reply(fmt.Sprintf("一次可以请求 1 到 %d 张色图。", settings.maxPictures))
	}
	if err := h.sendPictures(ctx, settings, count); err != nil {
		if ctx.Err() != nil {
			return err
		}
		if replyErr := ctx.Reply(failureReply); replyErr != nil {
			return errors.Join(err, fmt.Errorf("send failure notice: %w", replyErr))
		}
		return err
	}
	return nil
}

// parseCount 解析取图短语中的数量。
//
// 参数：
//   - text：数量捕获组，可为空、阿拉伯数字或受支持的中文数字。
//
// 返回：空串默认为 1；无法解析时为 0，由调用方统一检查范围。
func parseCount(text string) int {
	switch text {
	case "":
		return 1
	case "两":
		return 2
	case "十":
		return 10
	}
	for index, symbol := range []rune("零一二三四五六七八九") {
		if text == string(symbol) {
			return index
		}
	}
	count, err := strconv.Atoi(text)
	if err != nil {
		return 0
	}
	return count
}

// sendPictures 上传经校验的原图，并按目标平台一次发送。
//
// 参数：
//   - ctx：当前会话与媒体上传上下文。
//   - settings：此次请求读取的发送配置。
//   - count：已校验的图片数量。
//
// 返回：成功时为 nil；取图、上传、目标会话解析或发送失败时返回相应错误。
func (h *Handler) sendPictures(ctx *sdk.RegexContext, settings config, count int) error {
	pictures, err := h.source.Collect(ctx, count)
	if err != nil {
		return fmt.Errorf("collect pictures: %w", err)
	}
	chain := make(message.Chain, 0, count)
	for _, picture := range pictures {
		// 每张原图交给 Core 管理，避免多个内联片段合计超过 4 MiB 的 SDK 帧限制。
		ref, err := media.Upload(ctx, bytes.NewReader(picture.Content), picture.MIME)
		if err != nil {
			return fmt.Errorf("upload picture: %w", err)
		}
		chain = append(chain, message.Image(ref.Source()))
	}
	var content message.Content = chain
	if _, _, _, _, err := message.ParseSID(ctx.Session()); err != nil {
		return fmt.Errorf("resolve destination adapter: %w", err)
	}
	if settings.useForward(ctx.Event().AdapterID, count) {
		items := make([]message.ForwardItem, 0, count)
		for _, segment := range chain {
			items = append(items, message.ForwardItem{Chain: message.Chain{segment}})
		}
		content = message.Chain{message.ForwardSegment{Items: items}}
	}
	if _, err := ctx.Send(content); err != nil {
		return fmt.Errorf("send pictures: %w", err)
	}
	return nil
}

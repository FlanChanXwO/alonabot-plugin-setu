// Package pictures 读取按会话分级的插画并通过 SDK 媒体接口发送。
package pictures

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/permission/caller"
	"github.com/AlonaBot/AlonaBot/sdk/platform"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
)

const (
	trigger         = `^/?来[\s\p{Zs}]*(-?[0-9]+|[零〇一二两三四五六七八九十]+)?[\s\p{Zs}]*[份个张点](.*?)(?:福利|色|瑟|涩|塞)图(?:[\s\p{Zs}]+((?i:r18)))?$`
	officialAgentID = "alonabot-agent-official"
)

type pictureToolInput struct {
	Count *int     `json:"count,omitempty" jsonschema:"Number of pictures; defaults to one."`
	Tags  []string `json:"tags,omitempty" jsonschema:"Search tags. A standalone r18 requests adult pictures if this conversation allows them."`
}

type pictureToolResult struct {
	Status           string `json:"status"`
	AcceptedMessages int    `json:"accepted_messages"`
}

type pictureConversation interface {
	context.Context
	Config() config.Config
	T(string, ...any) string
	Adapter() (*platform.Client, error)
	Session() string
	Send(message.Content, ...send.Options) (*message.SendResult, error)
}

// Register 注册短语、图片工具和撤回任务，并为插件实例创建共享下载队列。
func Register(plugin *sdk.Plugin) {
	source := newPictureSource()
	plugin.Regex(trigger).ID("setu").Permission(permission.Anyone).Handle(source.handlePhrase)
	plugin.Tool("get_setu_image").
		Permission(caller.ID(officialAgentID)).
		Description("Fetch and send random illustrations to the current conversation.").DefaultPolicy(tool.DefaultAllow).
		Effect(tool.Write).
		Handle(source.handleTool)
	plugin.OnTask(revokePictures).Handle(revokeSentPictures)
}

// handlePhrase 解析取图短语，按会话策略发送图片，并保留业务失败及通知错误。
func (source *pictureSource) handlePhrase(ctx *sdk.RegexContext) error {
	count, tags, rating := ctx.Match()[1], ctx.Match()[2], ctx.Match()[3]
	request := parseRequest(parseCount(count), append(splitTags(tags), rating))
	result, err := source.deliver(ctx, request)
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

// handleTool 校验工具调用的会话目标，返回发送状态、确认数量和原始错误。
func (source *pictureSource) handleTool(ctx *sdk.ToolContext, input pictureToolInput) (pictureToolResult, error) {
	if ctx.Session() == "" {
		return pictureToolResult{Status: "failed"}, errcode.FailedPrecondition.New("picture tool requires a current conversation")
	}
	count := 1
	if input.Count != nil {
		count = *input.Count
	}
	sent, err := source.deliver(ctx, parseRequest(count, input.Tags))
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
		return result, errcode.InvalidArgument.New(inputError.localized(ctx))
	}
	return result, err
}

// deliver 按当前会话解析数量和分级，上传整批图片，发送后为确认回执登记撤回。
func (source *pictureSource) deliver(ctx pictureConversation, request pictureRequest) (*message.SendResult, error) {
	// 1. 在访问图源前按当前会话配置解析数量、内容分级和撤回范围。
	values := ctx.Config()
	request, err := request.resolve(values)
	if err != nil {
		return nil, err
	}
	revokeAfter, err := revokeDelay(values, request.adult)
	if err != nil {
		return nil, err
	}
	adapter, err := ctx.Adapter()
	if err != nil {
		return nil, fmt.Errorf("resolve destination adapter: %w", err)
	}

	// 2. 校验并上传整批图片后再发送，避免内联图片合计超过 SDK 帧限制。
	pictures, err := source.collect(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("collect pictures: %w", err)
	}
	chain := make(message.Chain, 0, request.count)
	for _, picture := range pictures {
		ref, err := media.Upload(ctx, bytes.NewReader(picture.content), picture.mime)
		if err != nil {
			return nil, fmt.Errorf("upload picture: %w", err)
		}
		chain = append(chain, message.Image(ref.Source()))
	}
	mode := values.String("forward_mode")
	if adapter.AdapterID() == "onebot11" && (mode == "always" || mode == "multi" && request.count > 1) {
		items := make([]message.ForwardItem, 0, request.count)
		for _, segment := range chain {
			items = append(items, message.ForwardItem{Chain: message.Chain{segment}})
		}
		chain = message.Chain{message.ForwardSegment{Items: items}}
	}

	// 3. 即使发送部分失败，也为有回执的消息登记撤回。
	result, sendErr := ctx.Send(chain)
	revokeErr := scheduleRevoke(ctx, result, revokeAfter)
	if sendErr != nil {
		sendErr = fmt.Errorf("send pictures: %w", sendErr)
	}
	return result, errors.Join(sendErr, revokeErr)
}

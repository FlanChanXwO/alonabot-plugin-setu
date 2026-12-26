// Package fortune 提供每日运势、刷新和个人偏好，聊天入口与 Agent 工具共用同一业务流程。
package fortune

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/permission/caller"
	"github.com/AlonaBot/AlonaBot/sdk/platform"
	"github.com/AlonaBot/AlonaBot/sdk/rule"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/delivery"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/gallery"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/store"
)

// groupAdmin 接受 Core 管理员或当前群的管理员。
var groupAdmin = permission.Admin.Or(permission.ChatAdmin)

// conversation 是命令、短语和工具上下文共有的会话能力。
type conversation interface {
	context.Context
	User() string
	Instance() string
	Session() string
	IsGroup() bool
	Has(permission.Permission) bool
	Config() config.Config
	Adapter() (*platform.Client, error)
	Send(message.Content, ...send.Options) (*message.SendResult, error)
}

// chat 在 conversation 之外提供回复文案的能力。
type chat interface {
	conversation
	T(string, ...any) string
	Reply(string, ...message.Segment) error
	Event() *message.Event
}

// Register 登记运势命令、短语，以及只允许 agentID 调用的工具。
func Register(plugin *sdk.Plugin, client *gallery.Client, agentID string) {
	s := &service{gallery: client, locks: locker{users: make(map[store.UserKey]*userLock)}}

	plugin.Command("今日运势").Alias("jrys").Permission(permission.User).Handle(s.handleCommand)
	plugin.Regex(`^/?(?:今日运势|jrys)$`).ID("fortune_phrase").Permission(permission.User).Rule(rule.NotCommand()).Handle(s.handlePhrase)
	plugin.Command("刷新运势").Permission(permission.User).Handle(s.handleRefresh)
	plugin.Command("刷新本群运势").Permission(groupAdmin).Handle(s.handleRefreshGroup)
	plugin.Command("刷新全局运势").Permission(permission.Admin).Handle(s.handleRefreshAll)

	group := plugin.Group("运势偏好")
	group.Command("查看").Permission(permission.User).Handle(s.handleShowPreference)
	group.Command("主题").Permission(permission.User).Handle(s.handleSetTheme)
	group.Command("标签").Permission(permission.User).Handle(s.handleSetTags)
	group.Command("重置主题").Permission(permission.User).Handle(s.handleResetTheme)
	group.Command("重置标签").Permission(permission.User).Handle(s.handleResetTags)
	plugin.Command("运势偏好").Permission(permission.User).Handle(s.handleShowPreference)

	agent := caller.ID(agentID)
	plugin.Tool("get_today_fortune").
		Permission(agent.And(permission.User)).
		Description("Send the current user's daily fortune card to the current conversation.").
		DefaultPolicy(tool.DefaultAllow).Effect(tool.Write).Handle(s.handleTool)
	plugin.Tool("refresh_my_fortune").
		Permission(agent.And(permission.User)).
		Description("Refresh the current user's daily fortune only when explicitly requested.").
		DefaultPolicy(tool.DefaultConfirm).Effect(tool.Destructive).Handle(s.handleRefreshTool)
	plugin.Tool("refresh_group_fortune").
		Permission(agent.And(groupAdmin)).
		Description("Refresh today's fortunes in the current group when explicitly requested by an administrator.").
		DefaultPolicy(tool.DefaultConfirm).Effect(tool.Destructive).Handle(s.handleRefreshGroupTool)
	plugin.Tool("refresh_all_fortune").
		Permission(agent.And(permission.Admin)).
		Description("Refresh all today's fortunes when explicitly requested by a Core administrator.").
		DefaultPolicy(tool.DefaultConfirm).Effect(tool.Destructive).Handle(s.handleRefreshAllTool)
}

// checkAvailable 要求当前会话和用户明确，并且会话没有关闭运势。
func checkAvailable(ctx conversation) error {
	if ctx.User() == "" || ctx.Session() == "" {
		return &failure{"fortune.context_required", errcode.FailedPrecondition.New("fortune requires a trusted user and a current conversation")}
	}
	if !ctx.Config().Bool("fortune_enabled") {
		return &failure{"fortune.disabled", errcode.PermissionDenied.New("fortune is disabled in this conversation")}
	}
	return nil
}

// userKey 返回当前用户的偏好标识。
func userKey(ctx conversation) store.UserKey {
	return store.UserKey{Instance: ctx.Instance(), User: ctx.User()}
}

// todayKey 检查运势可用，返回当前用户在本会话当天的运势标识。
func todayKey(ctx conversation) (store.FortuneKey, error) {
	if err := checkAvailable(ctx); err != nil {
		return store.FortuneKey{}, err
	}
	date, err := today(ctx.Config())
	return store.FortuneKey{Instance: ctx.Instance(), Session: ctx.Session(), User: ctx.User(), Date: date}, err
}

// deliver 取得当日运势后渲染并发送。渲染或发送失败时结果已保存，再次查看沿用同一份。
func (s *service) deliver(ctx conversation, name string) (*message.SendResult, drawing, error) {
	key, err := todayKey(ctx)
	if err != nil {
		return nil, drawing{}, err
	}
	adapter, err := ctx.Adapter()
	if err != nil {
		return nil, drawing{}, fmt.Errorf("resolve destination adapter: %w", err)
	}
	values := ctx.Config()
	result, err := s.draw(ctx, values, key, name)
	if err != nil {
		return nil, result, err
	}
	delay, err := delivery.RevokeDelay(values.String("fortune_auto_revoke_scope"), values.Int("auto_revoke_delay"), result.adult)
	if err != nil {
		return nil, result, err
	}
	image, err := s.themes.Render(ctx, result.theme, result.card)
	if err != nil {
		return nil, result, &failure{"fortune.render_failed", err}
	}
	sent, err := delivery.Send(ctx, [][]byte{image}, delivery.Options{
		AdapterID: adapter.AdapterID(), ForwardMode: values.String("forward_mode"), RevokeAfter: delay,
	})
	return sent, result, err
}

// refreshOne 清除 target 在本会话当天的运势。刷新他人，或会话未开放自行刷新时，需要管理员权限。
func (s *service) refreshOne(ctx conversation, target string) (int64, error) {
	key, err := todayKey(ctx)
	if err != nil {
		return 0, err
	}
	if (target != key.User || !ctx.Config().Bool("fortune_allow_user_refresh")) && !ctx.Has(groupAdmin) {
		return 0, &failure{"fortune.admin_required", errcode.PermissionDenied.New("fortune refresh requires administrator permission")}
	}
	key.User = target
	return s.refreshUser(ctx, key)
}

// refreshGroup 清除当前群当天的运势，管理员权限由登记处要求。
func (s *service) refreshGroup(ctx conversation) (int64, error) {
	key, err := todayKey(ctx)
	if err != nil {
		return 0, err
	}
	if !ctx.IsGroup() {
		return 0, &failure{"fortune.group_required", errcode.FailedPrecondition.New("group fortune refresh requires a group conversation")}
	}
	key.User = ""
	return s.refreshAll(ctx, key)
}

// refreshEveryone 清除全部实例和会话当天的运势，管理员权限由登记处要求。
func (s *service) refreshEveryone(ctx conversation) (int64, error) {
	key, err := todayKey(ctx)
	if err != nil {
		return 0, err
	}
	return s.refreshAll(ctx, store.FortuneKey{Date: key.Date})
}

// handleCommand 发送当前用户的今日运势。
func (s *service) handleCommand(ctx *sdk.CommandContext) error { return s.reply(ctx) }

// handlePhrase 响应不带命令前缀的今日运势短语。
func (s *service) handlePhrase(ctx *sdk.RegexContext) error { return s.reply(ctx) }

// reply 发送今日运势，消息未送达时回复失败提示。
func (s *service) reply(ctx chat) error {
	sent, _, err := s.deliver(ctx, ctx.Event().Actor.DisplayName)
	if err == nil || ctx.Err() != nil || sent != nil && sent.Status == message.SendAccepted {
		return err
	}
	return notify(ctx, err)
}

type refreshInput struct {
	User *sdk.UserID `arg:"user"`
}

// handleRefresh 刷新本人，或命令后提及的一位用户。
func (s *service) handleRefresh(ctx *sdk.CommandContext, input refreshInput) error {
	target := ctx.User()
	if input.User != nil {
		target = message.UID(ctx.AdapterID(), string(*input.User))
	}
	count, err := s.refreshOne(ctx, target)
	return replyRefreshed(ctx, count, err)
}

// handleRefreshGroup 刷新当前群今天的运势。
func (s *service) handleRefreshGroup(ctx *sdk.CommandContext) error {
	count, err := s.refreshGroup(ctx)
	return replyRefreshed(ctx, count, err)
}

// handleRefreshAll 刷新全局今天的运势。
func (s *service) handleRefreshAll(ctx *sdk.CommandContext) error {
	count, err := s.refreshEveryone(ctx)
	return replyRefreshed(ctx, count, err)
}

// replyRefreshed 回复清除数量，err 非空时改为回复失败提示。
func replyRefreshed(ctx chat, count int64, err error) error {
	if err != nil {
		return notify(ctx, err)
	}
	return ctx.Reply(ctx.T("fortune.refreshed", "count", count))
}

// notify 回复失败提示并返回原错误。没有对应文案的错误只提示失败，原因留在日志，避免把服务地址等内部信息发到聊天。
func notify(ctx chat, err error) error {
	key := "fortune.failed"
	var known *failure
	if errors.As(err, &known) {
		key = known.key
	}
	if replyErr := ctx.Reply(ctx.T(key)); replyErr != nil {
		return errors.Join(err, fmt.Errorf("send fortune failure notice: %w", replyErr))
	}
	return err
}

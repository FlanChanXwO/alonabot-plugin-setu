package fortune

import (
	"context"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/gallery"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/store"
)

type themeInput struct {
	Name string `arg:"theme,raw"`
}

type tagsInput struct {
	Tags string `arg:"tags,raw" default:""`
}

// setTheme 保存用户的主题偏好，name 为空时恢复会话配置，不影响已抽取的星级和配图。
func (s *service) setTheme(ctx context.Context, owner store.UserKey, name string) (store.Preference, error) {
	defer s.locks.user(owner)()
	pref, err := store.UserPreference(ctx, owner)
	if err != nil {
		return pref, err
	}
	pref.Theme = name
	return pref, store.SavePreference(ctx, &pref)
}

// setTags 保存用户的标签偏好并清除已保存的配图。set 为 false 时恢复会话配置，为 true 且 tags 为空时不带标签取图。
func (s *service) setTags(ctx context.Context, owner store.UserKey, tags []string, set bool) (store.Preference, error) {
	defer s.locks.user(owner)()
	pref, err := store.UserPreference(ctx, owner)
	if err != nil {
		return pref, err
	}
	pref.Tags, pref.TagsSet = tags, set
	return pref, store.SaveTags(ctx, &pref)
}

// handleShowPreference 显示当前用户的主题与标签偏好。
func (s *service) handleShowPreference(ctx *sdk.CommandContext) error {
	if err := checkAvailable(ctx); err != nil {
		return notify(ctx, err)
	}
	pref, err := store.UserPreference(ctx, userKey(ctx))
	return replyPreference(ctx, pref, err)
}

// handleSetTheme 保存名称或别名对应的主题。
func (s *service) handleSetTheme(ctx *sdk.CommandContext, input themeInput) error {
	if err := checkAvailable(ctx); err != nil {
		return notify(ctx, err)
	}
	themes, err := s.load(ctx)
	if err != nil {
		return notify(ctx, err)
	}
	id, ok := themes.Resolve(input.Name)
	if !ok {
		return notify(ctx, &failure{"fortune.unknown_theme", errcode.InvalidArgument.Errorf("unknown fortune theme %q", input.Name)})
	}
	pref, err := s.setTheme(ctx, userKey(ctx), id)
	return replyPreference(ctx, pref, err)
}

// handleSetTags 保存标签，不带参数时清空个人标签。
func (s *service) handleSetTags(ctx *sdk.CommandContext, input tagsInput) error {
	if err := checkAvailable(ctx); err != nil {
		return notify(ctx, err)
	}
	pref, err := s.setTags(ctx, userKey(ctx), gallery.SplitTags(input.Tags), true)
	return replyPreference(ctx, pref, err)
}

// handleResetTheme 让主题恢复会话配置。
func (s *service) handleResetTheme(ctx *sdk.CommandContext) error {
	if err := checkAvailable(ctx); err != nil {
		return notify(ctx, err)
	}
	pref, err := s.setTheme(ctx, userKey(ctx), "")
	return replyPreference(ctx, pref, err)
}

// handleResetTags 让标签恢复会话配置。
func (s *service) handleResetTags(ctx *sdk.CommandContext) error {
	if err := checkAvailable(ctx); err != nil {
		return notify(ctx, err)
	}
	pref, err := s.setTags(ctx, userKey(ctx), nil, false)
	return replyPreference(ctx, pref, err)
}

// replyPreference 回复当前偏好，err 非空时改为回复失败提示。
func replyPreference(ctx *sdk.CommandContext, pref store.Preference, err error) error {
	if err != nil {
		return notify(ctx, err)
	}
	theme, tags := pref.Theme, strings.Join(pref.Tags, "、")
	if theme == "" {
		theme = ctx.T("fortune.preference_default")
	}
	if !pref.TagsSet {
		tags = ctx.T("fortune.preference_default")
	}
	return ctx.Reply(ctx.T("fortune.preference", "theme", theme, "tags", tags))
}

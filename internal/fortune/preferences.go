package fortune

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/illustration"
	"strings"
)

type themeInput struct {
	Name string `arg:"theme,raw"`
}

type tagsInput struct {
	Tags string `arg:"tags,raw" default:""`
}

// changePreference 更新个人主题或标签；标签更改保留星级并释放各会话的配图。
func (service *service) changePreference(ctx fortuneContext, field, value string) (preference, error) {
	if err := checkFortune(ctx); err != nil {
		return preference{}, err
	}
	service.scope.RLock()
	defer service.scope.RUnlock()
	key := UserIdentity{Instance: ctx.Instance(), User: ctx.User()}
	unlock := service.lockUser(key)
	defer unlock()
	pref, err := readPreference(ctx, key)
	if err != nil {
		return pref, err
	}
	switch field {
	case "theme":
		if err = service.loadRenderer(ctx); err != nil {
			return pref, err
		}
		pref.Theme, err = service.renderer.Resolve(value)
	case "tags":
		pref.Tags = illustration.SplitTags(value)
		pref.TagsSet = true
	case "reset_theme":
		pref.Theme = ""
	case "reset_tags":
		pref.Tags = nil
		pref.TagsSet = false
	}
	if err != nil {
		return pref, err
	}
	if field != "" {
		err = savePreference(ctx, &pref, field == "tags" || field == "reset_tags")
	}
	return pref, err
}

// preferenceText 按当前会话语言显示个人偏好与原版主题名称。
func preferenceText(ctx fortuneContext, pref preference) string {
	theme := pref.Theme
	if theme == "" {
		theme = ctx.T("fortune.preference_default")
	}
	tags := strings.Join(pref.Tags, "、")
	if !pref.TagsSet {
		tags = ctx.T("fortune.preference_default")
	}
	return ctx.T("fortune.preference", "theme", theme, "tags", tags)
}

// showPreference 显示当前用户跨会话共享的运势主题与标签。
func (service *service) showPreference(ctx *sdk.CommandContext) error {
	return service.replyPreference(ctx, "", "")
}

// setTheme 保存已解析的个人主题别名。
func (service *service) setTheme(ctx *sdk.CommandContext, input themeInput) error {
	return service.replyPreference(ctx, "theme", input.Name)
}

// setTags 保存原始搜索标签，空输入明确清空个人标签。
func (service *service) setTags(ctx *sdk.CommandContext, input tagsInput) error {
	return service.replyPreference(ctx, "tags", input.Tags)
}

// resetTheme 清除个人主题，后续查看沿用当前会话配置。
func (service *service) resetTheme(ctx *sdk.CommandContext) error {
	return service.replyPreference(ctx, "reset_theme", "")
}

// resetTags 清除个人标签覆盖，后续取图沿用当前会话标签。
func (service *service) resetTags(ctx *sdk.CommandContext) error {
	return service.replyPreference(ctx, "reset_tags", "")
}

// replyPreference 更新或读取偏好，并发送对应语言的摘要。
func (service *service) replyPreference(ctx *sdk.CommandContext, field, value string) error {
	pref, err := service.changePreference(ctx, field, strings.TrimSpace(value))
	if err != nil {
		return notify(ctx, err)
	}
	return ctx.Reply(preferenceText(ctx, pref))
}

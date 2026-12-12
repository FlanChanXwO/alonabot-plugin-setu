package fortune

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/rule"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
)

const fortuneTrigger = `^/?(?:今日运势|jrys)$`

// Register 注册今日运势、刷新、个人偏好和官方 Agent 工具，并登记受管迁移。
func Register(plugin *sdk.Plugin, source imageSource, agentID string) {
	service := &service{source: source, locks: make(map[UserIdentity]*userLock)}
	plugin.Command("今日运势").Alias("jrys").Permission(permission.User).Handle(service.command)
	plugin.Regex(fortuneTrigger).ID("fortune_phrase").Permission(permission.User).Rule(rule.NotCommand()).Handle(service.phrase)
	plugin.Command("刷新运势").Permission(permission.User).Handle(service.refreshCommand)
	plugin.Command("刷新本群运势").Permission(permission.Admin.Or(permission.ChatAdmin)).Handle(service.refreshGroupCommand)
	plugin.Command("刷新全局运势").Permission(permission.Admin).Handle(service.refreshAllCommand)
	group := plugin.Group("运势偏好")
	group.Command("查看").Permission(permission.User).Handle(service.showPreference)
	group.Command("主题").Args("theme").RawTail().Permission(permission.User).Handle(service.setTheme)
	group.Command("标签").Args("tags").RawTail().Optional("tags").Permission(permission.User).Handle(service.setTags)
	group.Command("重置主题").Permission(permission.User).Handle(service.resetTheme)
	group.Command("重置标签").Permission(permission.User).Handle(service.resetTags)
	plugin.Command("运势偏好").Permission(permission.User).Handle(service.showPreference)
	plugin.Tool("get_today_fortune").Access(tool.AccessAllowlist, agentID).Description("Send the current user's daily fortune card to the current conversation.").DefaultPolicy(tool.DefaultAllow).Effect(tool.Write).Handle(service.getTool)
	plugin.Tool("refresh_my_fortune").Access(tool.AccessAllowlist, agentID).Description("Refresh the current user's daily fortune only when explicitly requested.").DefaultPolicy(tool.DefaultConfirm).Effect(tool.Destructive).Handle(service.refreshUserTool)
	plugin.Tool("refresh_group_fortune").Access(tool.AccessAllowlist, agentID).Description("Refresh today's fortunes in the current group when explicitly requested by an administrator.").DefaultPolicy(tool.DefaultConfirm).Effect(tool.Destructive).Handle(service.refreshGroupTool)
	plugin.Tool("refresh_all_fortune").Access(tool.AccessAllowlist, agentID).Description("Refresh all today's fortunes when explicitly requested by a Core administrator.").DefaultPolicy(tool.DefaultConfirm).Effect(tool.Destructive).Handle(service.refreshAllTool)
	registerStorage(plugin)
}

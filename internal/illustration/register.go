// Package illustration 解析插画请求，查询固定图源并将结果交给发送流程。
package illustration

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/permission/caller"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
)

// Register 将取图短语和图片工具连接到共用的插画流程。
func Register(plugin *sdk.Plugin, source *Source, agentID string) {
	service := &handler{source: source}
	plugin.Regex(trigger).ID("setu").Permission(permission.Anyone).Handle(service.handlePhrase)
	plugin.Tool("get_setu_image").
		Permission(caller.ID(agentID)).
		Description("Fetch and send random illustrations to the current conversation.").DefaultPolicy(tool.DefaultAllow).
		Effect(tool.Write).
		Handle(service.handleTool)
}

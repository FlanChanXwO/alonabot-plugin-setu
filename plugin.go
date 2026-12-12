// Package plugin 提供插件的公开构造入口。
package plugin

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/delivery"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/fortune"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/illustration"
)

const officialAgentID = "alonabot-agent-official"

// New 组装共享图源、图片发送和今日运势，返回可交给 SDK 运行的独立插件。
func New() *sdk.Plugin {
	p := sdk.NewPlugin(componentResources())
	source := illustration.NewSource()
	illustration.Register(p, source, officialAgentID)
	delivery.Register(p)
	fortune.Register(p, source, officialAgentID)
	return p
}

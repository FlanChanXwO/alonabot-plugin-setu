// Package plugin 提供插件的公开构造入口。
package plugin

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/gormdb"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/delivery"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/fortune"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/gallery"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/illustration"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/store"
)

const officialAgentID = "alonabot-agent-official"

// New 创建共享的图源客户端并登记各功能，返回可交给 SDK 运行的独立插件。
func New() *sdk.Plugin {
	p := sdk.NewPlugin(componentResources())
	gormdb.Migrations(p, store.Migrations)
	client := gallery.New()
	illustration.Register(p, client, officialAgentID)
	delivery.Register(p)
	fortune.Register(p, client, officialAgentID)
	return p
}

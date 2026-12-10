// Package plugin 提供插件的公开构造入口。
package plugin

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/pictures"
)

// New 创建独立插件并注册取图短语、图片工具和撤回任务。
//
// 返回：已登记取图路由、可交给 SDK 运行的插件。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	pictures.Register(p)
	return p
}

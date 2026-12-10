// Package handler 装配插件对外响应的聊天路由。
package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/handler/request"
)

// trigger 匹配整条取图短语，第一组捕获可省略的数量。
const trigger = `^来(-?[0-9]+|[零〇一二两三四五六七八九十]+)?份色图$`

// Register 把取图正则注册到插件，沿用 setu 路由 ID 和公开权限。
//
// 参数：
//   - p：本次启动创建的插件；每次注册建立独立的取图处理器。
func Register(p *sdk.Plugin) {
	h := request.New()
	p.Regex(trigger).ID("setu").Permission(permission.Anyone).Handle(h.Send)
}

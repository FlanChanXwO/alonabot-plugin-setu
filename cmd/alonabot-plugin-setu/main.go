// Package main 启动 Setu 插件进程。
package main

import (
	"log/slog"
	"os"

	"github.com/AlonaBot/AlonaBot/sdk"
	plugin "github.com/FlanChanXwO/alonabot-plugin-setu"
)

// main 将已注册的插件交给 SDK 运行，启动失败时以非零状态退出。
func main() {
	if err := sdk.Run(plugin.New()); err != nil {
		slog.Error("Plugin process stopped", "error", err)
		os.Exit(1)
	}
}

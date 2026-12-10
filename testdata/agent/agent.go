// Package agent 通过 Core 的工具入口验证 Setu 的会话行为。
package agent

import (
	"encoding/json"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
)

const name = "alonabot-plugin-setu/get_setu_image"

// New 注册测试专用命令，先确认工具可见，再调用工具。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	p.Regex(`^test setu (.*)$`).Handle(invokeSetu)
	return p
}

// invokeSetu 检查 Setu 工具对调用者可见且默认允许，再调用并回复结果。
func invokeSetu(ctx *sdk.RegexContext) error {
	tools, err := tool.List(ctx)
	if err != nil {
		return err
	}
	for _, entry := range tools {
		if entry.Name == name && entry.Policy == tool.PolicyAllow {
			result, err := tool.Invoke(ctx, name, json.RawMessage(ctx.Match()[1]))
			if err != nil {
				return err
			}
			return ctx.Reply(string(result))
		}
	}
	return fmt.Errorf("default Setu tool policy was not available")
}

//go:build setu_external_assets

package plugin

import "github.com/AlonaBot/AlonaBot/sdk/component"

// componentResources 让 CLI 注入工程身份和配置，由安装包提供外置资产。
func componentResources() component.Metadata {
	return component.Metadata{}
}

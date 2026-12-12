//go:build !setu_external_assets

package plugin

import (
	"embed"

	"github.com/AlonaBot/AlonaBot/sdk/component"
)

//go:embed plugin.yaml plugin_config_schema.json i18n assets
var projectResources embed.FS

// componentResources 将普通 Go 构建的身份、配置、文案和资产交给 SDK 管理。
func componentResources() component.Metadata {
	return component.FromFS(projectResources)
}

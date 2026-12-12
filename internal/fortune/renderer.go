// Package fortune 保存每日运势与个人偏好，并通过 h2i 渲染主题卡片。
package fortune

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/AlonaBot/AlonaBot/sdk/render"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/delivery"
)

const starLevels = 8

var themeNames = []string{"arona", "endfield", "persona5", "minecraft", "minimal"}

// Card 保留渲染所需的用户、日期、已抽取运势文案和配图。
type Card struct {
	Username    string
	Date        string
	Stars       int
	Description string
	Tip         string
	Image       delivery.Image
}

type themeMetadata struct {
	Name    string   `json:"name"`
	Aliases []string `json:"aliases"`
	Width   int      `json:"width"`
}

type themeText struct {
	Titles   []string            `json:"titles"`
	Messages map[string][]string `json:"messages"`
	Tips     map[string][]string `json:"tip"`
}

type theme struct {
	metadata themeMetadata
	text     themeText
	template *template.Template
	css      template.CSS
}

type cardView struct {
	Card
	Title          string
	Image          template.URL
	CSS            template.CSS
	ThemeColor     string
	DimensionClass string
	StarIndexes    [7]int
}

// Renderer 保存已加载的主题与 SDK 渲染资源，可并发构造卡片请求。
type Renderer struct {
	themes  map[string]theme
	aliases map[string]string
	assets  fs.FS
}

// NewRenderer 从主题资源根加载五套 Go 模板，保留资源读取及解析错误。
func NewRenderer(assets fs.FS) (*Renderer, error) {
	renderer := &Renderer{assets: assets, themes: make(map[string]theme), aliases: map[string]string{"random": "random", "随机": "random"}}
	for _, name := range themeNames {
		loaded, err := loadTheme(assets, name)
		if err != nil {
			return nil, err
		}
		renderer.themes[name] = loaded
		for _, alias := range append(loaded.metadata.Aliases, name) {
			renderer.aliases[strings.ToLower(strings.TrimSpace(alias))] = name
		}
	}
	return renderer, nil
}

// loadTheme 读取主题元数据、文案、CSS 和模板，保留原版资源引用。
func loadTheme(assets fs.FS, name string) (theme, error) {
	var result theme
	root := path.Join("fortune", name)
	metadata, err := fs.ReadFile(assets, path.Join(root, "template.json"))
	if err != nil {
		return result, fmt.Errorf("read theme metadata: %w", err)
	}
	if err = json.Unmarshal(metadata, &result.metadata); err != nil {
		return result, fmt.Errorf("decode theme metadata: %w", err)
	}
	text, err := fs.ReadFile(assets, path.Join(root, "text.json"))
	if err != nil {
		return result, fmt.Errorf("read theme text: %w", err)
	}
	if err = json.Unmarshal(text, &result.text); err != nil {
		return result, fmt.Errorf("decode theme text: %w", err)
	}
	if len(result.text.Titles) != starLevels {
		return result, fmt.Errorf("theme %s must define eight fortune titles", name)
	}
	for stars := range starLevels {
		key := strconv.Itoa(stars)
		if len(result.text.Messages[key]) == 0 || len(result.text.Tips[key]) == 0 {
			return result, fmt.Errorf("theme %s has no messages or tips for %d stars", name, stars)
		}
	}
	css, err := fs.ReadFile(assets, path.Join(root, "index.css"))
	if err != nil {
		return result, fmt.Errorf("read theme CSS: %w", err)
	}
	// CSS 只来自随包维护的主题；字体由 SDK Assets 交给 h2i 加载。
	result.css = template.CSS(css)
	html, err := fs.ReadFile(assets, path.Join(root, "index.gohtml"))
	if err != nil {
		return result, fmt.Errorf("read theme template: %w", err)
	}
	result.template, err = template.New(name).Funcs(template.FuncMap{"shortName": shortName, "runes": utf8.RuneCountInString, "angle": petalAngle}).Parse(string(html))
	if err != nil {
		return result, fmt.Errorf("parse theme %s: %w", name, err)
	}
	return result, nil
}

// shortName 保留原模板按 Unicode 字符取前十二字的显示规则。
func shortName(name string) string {
	characters := []rune(name)
	return string(characters[:min(12, len(characters))])
}

// petalAngle 按原简约主题计算七片花瓣的旋转角度。
func petalAngle(index int) string {
	return strconv.FormatFloat(float64(index)*360/7, 'f', -1, 64)
}

// Resolve 将原版中英文主题别名解析为主题标识，保留未知输入的错误。
func (renderer *Renderer) Resolve(name string) (string, error) {
	theme, ok := renderer.aliases[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return "", fmt.Errorf("unknown fortune theme %q", name)
	}
	return theme, nil
}

// Build 将固定运势结果装入对应模板，指定 h2i Chromium 和原版截图尺寸。
func (renderer *Renderer) Build(name string, card Card) (render.Request, error) {
	selected, ok := renderer.themes[name]
	if !ok {
		return render.Request{}, fmt.Errorf("unknown fortune theme %q", name)
	}
	view := cardView{Card: card, Title: selected.text.Titles[card.Stars], CSS: selected.css, StarIndexes: [7]int{0, 1, 2, 3, 4, 5, 6}}
	switch {
	case card.Stars >= 6:
		view.ThemeColor = "theme-red"
		view.DimensionClass = "bg-end"
	case card.Stars >= 4:
		view.ThemeColor = "theme-gold"
		view.DimensionClass = "bg-overworld"
	case card.Stars >= 2:
		view.ThemeColor = "theme-blue"
		view.DimensionClass = "bg-caves"
	default:
		view.ThemeColor = "theme-gray"
		view.DimensionClass = "bg-nether"
	}
	if len(card.Image.Content) > 0 {
		// 配图字节与 MIME 已经过图源校验，生成的 data URL 只包含 base64 内容。
		view.Image = template.URL("data:" + card.Image.MIME + ";base64," + base64.StdEncoding.EncodeToString(card.Image.Content))
	}
	return render.Request{Template: selected.template, Data: view, Assets: renderer.assets, Engine: render.Chromium, Options: render.Options{ViewportWidth: selected.metadata.Width, ViewportHeight: 1, DeviceScaleFactor: 1, Transparent: true, Format: render.PNG}}, nil
}

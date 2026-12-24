// Package theme 加载运势主题，按主题抽取文案并经 h2i 渲染卡片，不决定用哪套主题。
package theme

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/AlonaBot/AlonaBot/sdk/render"
)

const (
	// Random 是「随机主题」选项解析后的标识，不对应实际主题。
	Random = "random"
	// StarLevels 是星级档数，星级取值为 0 到 StarLevels-1。
	StarLevels = 8
)

// Card 是渲染一张运势卡片所需的内容，Image 为空时不显示配图。
type Card struct {
	Username    string
	Date        string
	Stars       int
	Description string
	Tip         string
	Image       []byte
}

type metadata struct {
	Aliases []string `json:"aliases"`
	Width   int      `json:"width"`
}

type texts struct {
	Titles   []string            `json:"titles"`
	Messages map[string][]string `json:"messages"`
	Tips     map[string][]string `json:"tip"`
}

type theme struct {
	metadata metadata
	texts    texts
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

// Set 保存已加载的全部主题，加载后只读，可并发使用。
type Set struct {
	themes  map[string]theme
	aliases map[string]string
	assets  fs.FS
}

// Load 从 assets 目录加载五套主题，任一主题的资源缺失或无效时返回错误。
func Load(assets fs.FS) (*Set, error) {
	set := &Set{assets: assets, themes: make(map[string]theme), aliases: map[string]string{Random: Random, "随机": Random}}
	for _, name := range []string{"arona", "endfield", "persona5", "minecraft", "minimal"} {
		loaded, err := loadTheme(assets, name)
		if err != nil {
			return nil, err
		}
		set.themes[name] = loaded
		for _, alias := range append(loaded.metadata.Aliases, name) {
			set.aliases[strings.ToLower(strings.TrimSpace(alias))] = name
		}
	}
	return set, nil
}

// loadTheme 读取主题元数据、文案、CSS 和模板，保留原版资源引用。
func loadTheme(assets fs.FS, name string) (theme, error) {
	var result theme
	root := path.Join("fortune", name)
	raw, err := fs.ReadFile(assets, path.Join(root, "template.json"))
	if err != nil {
		return result, fmt.Errorf("read theme metadata: %w", err)
	}
	if err = json.Unmarshal(raw, &result.metadata); err != nil {
		return result, fmt.Errorf("decode theme metadata: %w", err)
	}
	text, err := fs.ReadFile(assets, path.Join(root, "text.json"))
	if err != nil {
		return result, fmt.Errorf("read theme text: %w", err)
	}
	if err = json.Unmarshal(text, &result.texts); err != nil {
		return result, fmt.Errorf("decode theme text: %w", err)
	}
	if len(result.texts.Titles) != StarLevels {
		return result, fmt.Errorf("theme %s must define eight fortune titles", name)
	}
	for stars := range StarLevels {
		key := strconv.Itoa(stars)
		if len(result.texts.Messages[key]) == 0 || len(result.texts.Tips[key]) == 0 {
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

// Resolve 将主题名称或中英文别名解析为主题标识，随机选项解析为 Random，未知名称返回 false。
func (set *Set) Resolve(name string) (string, bool) {
	id, ok := set.aliases[strings.ToLower(strings.TrimSpace(name))]
	return id, ok
}

// Pick 从主题 id 对应星级的文案中随机抽取描述和提示，id 必须来自 Resolve 且不是 Random。
func (set *Set) Pick(id string, stars int) (description, tip string) {
	level := strconv.Itoa(stars)
	messages, tips := set.themes[id].texts.Messages[level], set.themes[id].texts.Tips[level]
	return messages[rand.IntN(len(messages))], tips[rand.IntN(len(tips))]
}

// Render 用主题 id 的模板渲染卡片，返回透明背景的 PNG。id 的要求与 Pick 相同。
func (set *Set) Render(ctx context.Context, id string, card Card) ([]byte, error) {
	selected := set.themes[id]
	view := cardView{Card: card, Title: selected.texts.Titles[card.Stars], CSS: selected.css, StarIndexes: [7]int{0, 1, 2, 3, 4, 5, 6}}
	switch {
	case card.Stars >= 6:
		view.ThemeColor, view.DimensionClass = "theme-red", "bg-end"
	case card.Stars >= 4:
		view.ThemeColor, view.DimensionClass = "theme-gold", "bg-overworld"
	case card.Stars >= 2:
		view.ThemeColor, view.DimensionClass = "theme-blue", "bg-caves"
	default:
		view.ThemeColor, view.DimensionClass = "theme-gray", "bg-nether"
	}
	if len(card.Image) > 0 {
		// 类型由内容检测得出，其余部分只含 base64 字符，拼成的 data URL 不会带入外部文本。
		view.Image = template.URL("data:" + http.DetectContentType(card.Image) + ";base64," + base64.StdEncoding.EncodeToString(card.Image))
	}
	result, err := render.Image(ctx, render.Request{
		Template: selected.template, Data: view, Assets: set.assets, Engine: render.Chromium,
		Options: render.Options{ViewportWidth: selected.metadata.Width, ViewportHeight: 1, DeviceScaleFactor: 1, Transparent: true, Format: render.PNG},
	})
	if err != nil {
		return nil, fmt.Errorf("render fortune card: %w", err)
	}
	return result.ImageBytes, nil
}

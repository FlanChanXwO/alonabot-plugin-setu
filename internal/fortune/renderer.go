// Package fortune 保存每日运势与个人偏好，并通过 h2i 渲染主题卡片。
package fortune

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"mime"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/AlonaBot/AlonaBot/sdk/render"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/delivery"
)

//go:embed templates
var templateAssets embed.FS

const starLevels = 8

var themeNames = []string{"arona", "endfield", "persona5", "minecraft", "minimal"}
var cssResources = regexp.MustCompile(`url\(([^)]+)\)`)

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

// Renderer 加载五套内置 Go 模板与原版资源；零值可直接使用。
type Renderer struct {
	once    sync.Once
	themes  map[string]theme
	aliases map[string]string
	assets  fs.FS
	err     error
}

// initialize 加载并校验打包资源，保留主题初始化的错误。
func (renderer *Renderer) initialize() {
	renderer.once.Do(func() {
		renderer.assets, renderer.err = fs.Sub(templateAssets, "templates")
		if renderer.err != nil {
			return
		}
		renderer.themes = make(map[string]theme)
		renderer.aliases = map[string]string{"random": "random", "随机": "random"}
		for _, name := range themeNames {
			loaded, err := loadTheme(renderer.assets, name)
			if err != nil {
				renderer.err = err
				return
			}
			renderer.themes[name] = loaded
			for _, alias := range append(loaded.metadata.Aliases, name) {
				renderer.aliases[strings.ToLower(strings.TrimSpace(alias))] = name
			}
		}
	})
}

// loadTheme 读取主题元数据、文案、CSS 和模板，并将字体路径定位到资源根。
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
	var resourceError error
	cssText := cssResources.ReplaceAllStringFunc(string(css), func(match string) string {
		ref := strings.Trim(cssResources.FindStringSubmatch(match)[1], " \"'")
		if strings.HasPrefix(ref, "data:") || strings.Contains(ref, "://") || strings.HasPrefix(ref, "#") {
			return match
		}
		resourcePath := path.Join(root, ref)
		content, err := fs.ReadFile(assets, resourcePath)
		if err != nil {
			resourceError = errors.Join(resourceError, fmt.Errorf("read theme resource %s: %w", resourcePath, err))
			return match
		}
		mediaType := mime.TypeByExtension(path.Ext(resourcePath))
		if mediaType == "" {
			mediaType = "application/octet-stream"
		}
		return "url('data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(content) + "')"
	})
	if resourceError != nil {
		return result, resourceError
	}
	// 字体与原模板一样内嵌，避免渲染环境替换资源加载方式。
	// CSS 仅来自随包维护的资源，用户显示名与文案仍由 html/template 转义。
	result.css = template.CSS(cssText)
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
	renderer.initialize()
	if renderer.err != nil {
		return "", renderer.err
	}
	theme, ok := renderer.aliases[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return "", fmt.Errorf("unknown fortune theme %q", name)
	}
	return theme, nil
}

// Build 将固定运势结果装入对应模板，指定 h2i Chromium 和原版截图尺寸。
func (renderer *Renderer) Build(name string, card Card) (render.Request, error) {
	renderer.initialize()
	if renderer.err != nil {
		return render.Request{}, renderer.err
	}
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
	return render.Request{Template: selected.template, Data: view, Engine: render.Chromium, Options: render.Options{ViewportWidth: selected.metadata.Width, ViewportHeight: 1, DeviceScaleFactor: 1, Transparent: true, Format: render.PNG}}, nil
}

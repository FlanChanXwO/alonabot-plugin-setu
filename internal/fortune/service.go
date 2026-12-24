package fortune

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"time"
	_ "time/tzdata" // 发行包在缺少系统时区资料时仍可使用配置时区。

	"github.com/AlonaBot/AlonaBot/sdk/component"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/platform"
	"github.com/AlonaBot/AlonaBot/sdk/render"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/delivery"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/illustration"
)

const (
	safeRating  = "sfw"
	adultRating = "r18"
	mixedRating = "mix"
	randomTheme = "random"
)

var starWeights = [starLevels]int{100, 150, 200, 250, 150, 120, 70, 5}

type fortuneFailure struct {
	key   string
	cause error
}

// Error 返回业务拒绝的英文原因。
func (failure *fortuneFailure) Error() string { return failure.cause.Error() }

// Unwrap 保留权限或输入错误的 SDK 错误码。
func (failure *fortuneFailure) Unwrap() error { return failure.cause }

type fortuneContext interface {
	context.Context
	User() string
	Instance() string
	Session() string
	IsGroup() bool
	Has(permission.Permission) bool
	Config() config.Config
	T(string, ...any) string
	Adapter() (*platform.Client, error)
	Send(message.Content, ...send.Options) (*message.SendResult, error)
}

type imageSource interface {
	Fetch(context.Context, illustration.Request) ([]delivery.Image, error)
}

type userLock struct {
	mutex      sync.Mutex
	references int
}

type service struct {
	source        imageSource
	renderer      *Renderer
	resources     sync.Once
	resourceError error
	// scope 使群和全局刷新与所有用户读写互斥。
	scope sync.RWMutex
	users sync.Mutex
	locks map[UserIdentity]*userLock
}

// loadRenderer 在运势首次使用时读取 SDK 受管资产，缓存同一实例的加载结果。
func (service *service) loadRenderer(ctx context.Context) error {
	service.resources.Do(func() {
		packageDir := component.PackageDir(ctx)
		if packageDir == "" {
			service.resourceError = fmt.Errorf("fortune assets require a managed component package directory")
			return
		}
		assets := os.DirFS(filepath.Join(packageDir, "assets"))
		service.renderer, service.resourceError = NewRenderer(assets)
	})
	return service.resourceError
}

// lockUser 序列化同一实例用户的运势与偏好操作，并在末次释放时移除锁。
func (service *service) lockUser(key UserIdentity) func() {
	service.users.Lock()
	entry := service.locks[key]
	if entry == nil {
		entry = &userLock{}
		service.locks[key] = entry
	}
	entry.references++
	service.users.Unlock()
	entry.mutex.Lock()
	return func() {
		entry.mutex.Unlock()
		service.users.Lock()
		entry.references--
		if entry.references == 0 {
			delete(service.locks, key)
		}
		service.users.Unlock()
	}
}

// today 按已配置的时区确定当前日期，保留无效时区的错误。
func today(values config.Config) (string, error) {
	zone, err := time.LoadLocation(values.String("fortune_timezone"))
	if err != nil {
		return "", fmt.Errorf("load fortune timezone: %w", err)
	}
	return time.Now().In(zone).Format(time.DateOnly), nil
}

// checkFortune 验证运势入口的可信用户、目标与会话开关。
func checkFortune(ctx fortuneContext) error {
	if ctx.User() == "" || ctx.Instance() == "" || ctx.Session() == "" {
		return &fortuneFailure{key: "fortune.context_required", cause: errcode.FailedPrecondition.New("fortune requires a trusted user and current conversation")}
	}
	if !ctx.Config().Bool("fortune_enabled") {
		return &fortuneFailure{key: "fortune.disabled", cause: errcode.PermissionDenied.New("fortune is disabled in this conversation")}
	}
	return nil
}

// selectRating 根据运势独立配置选择分级，在取图前检查会话的 R18 允许范围。
func selectRating(values config.Config) (bool, error) {
	mode := values.String("fortune_content_mode")
	if mode != safeRating && values.String("content_mode") == safeRating {
		return false, fmt.Errorf("fortune content mode %s requires a conversation that allows R18 pictures", mode)
	}
	return mode == adultRating || mode == mixedRating && rand.IntN(2) == 1, nil
}

// drawStars 沿用原版零到七星的相对抽取权重。
func drawStars() int {
	total := 0
	for _, weight := range starWeights {
		total += weight
	}
	selected := rand.IntN(total)
	for stars, weight := range starWeights[:starLevels-1] {
		if selected < weight {
			return stars
		}
		selected -= weight
	}
	return starLevels - 1
}

// chooseTheme 优先个人偏好，随机主题在当日首次查看时固定。
func (service *service) chooseTheme(values config.Config, pref preference, record *dailyFortune) (string, error) {
	name := values.String("fortune_theme")
	if pref.Theme != "" {
		name = pref.Theme
	}
	name, err := service.renderer.Resolve(name)
	if err != nil {
		return "", err
	}
	if name != randomTheme {
		return name, nil
	}
	if record.RandomTheme != "" {
		return record.RandomTheme, nil
	}
	candidates := values.Strings("fortune_random_themes")
	if len(candidates) == 0 {
		return "", fmt.Errorf("fortune random themes must not be empty")
	}
	for _, candidate := range candidates {
		resolved, err := service.renderer.Resolve(candidate)
		if err != nil {
			return "", err
		}
		if resolved == randomTheme {
			return "", fmt.Errorf("fortune random theme candidates must name a fixed theme")
		}
	}
	name, err = service.renderer.Resolve(candidates[rand.IntN(len(candidates))])
	if err != nil {
		return "", err
	}
	record.RandomTheme = name
	return name, nil
}

// deliver 获取或创建当日结果，固定配图和主题文案后经 h2i 渲染并发送。
func (service *service) deliver(ctx fortuneContext, username string) (*message.SendResult, Card, string, error) {
	var card Card
	if err := checkFortune(ctx); err != nil {
		return nil, card, "", err
	}
	values := ctx.Config()
	date, err := today(values)
	if err != nil {
		return nil, card, "", err
	}
	// 分级配置的冲突先于图源和渲染调用处理。
	adult, err := selectRating(values)
	if err != nil {
		return nil, card, "", err
	}
	adapter, err := ctx.Adapter()
	if err != nil {
		return nil, card, "", err
	}

	// 1. 个人偏好与各会话的同日运势共用用户锁；范围刷新使用外层写锁。
	service.scope.RLock()
	defer service.scope.RUnlock()
	unlock := service.lockUser(UserIdentity{Instance: ctx.Instance(), User: ctx.User()})
	defer unlock()
	if err = ctx.Err(); err != nil {
		return nil, card, "", err
	}
	pref, err := readPreference(ctx, UserIdentity{Instance: ctx.Instance(), User: ctx.User()})
	if err != nil {
		return nil, card, "", err
	}
	key := DailyIdentity{Instance: ctx.Instance(), Session: ctx.Session(), User: ctx.User(), Date: date}
	record, exists, err := readFortune(ctx, key)
	if err != nil {
		return nil, card, "", err
	}
	if !exists {
		record = dailyFortune{DailyIdentity: key, DisplayName: username, Stars: drawStars(), Adult: adult, Texts: make(map[string]selectedText)}
		if err = createFortune(ctx, &record); err != nil {
			return nil, card, "", err
		}
	}
	// 配图尚未生成或被标签修改清除时，按当前设置选择新的配图分级。
	if len(record.Image) == 0 {
		record.Adult = adult
	}
	// 命令提供真实显示名；工具读取沿用已观察到的名字。
	if username != ctx.User() {
		record.DisplayName = username
	}
	if record.Adult && (values.String("content_mode") == safeRating || values.String("fortune_content_mode") == safeRating) {
		return nil, card, "", &fortuneFailure{key: "fortune.saved_r18", cause: errcode.PermissionDenied.New("saved fortune contains R18 content that current settings no longer allow")}
	}
	if err = service.loadRenderer(ctx); err != nil {
		return nil, card, "", err
	}
	theme, err := service.chooseTheme(values, pref, &record)
	if err != nil {
		return nil, card, "", err
	}
	delay, err := delivery.RevokeDelay(values.String("fortune_auto_revoke_scope"), values.Int("auto_revoke_delay"), record.Adult)
	if err != nil {
		return nil, card, "", err
	}

	// 2. 配图成功后持久保存字节，重复查看和重启均复用同一张图片。
	if len(record.Image) == 0 {
		tags := illustration.SplitTags(values.String("fortune_tags"))
		if pref.TagsSet {
			tags = pref.Tags
		}
		images, err := service.source.Fetch(ctx, illustration.Request{Count: 1, Tags: tags, Adult: record.Adult})
		if err != nil {
			return nil, card, theme, fmt.Errorf("collect fortune image: %w", err)
		}
		record.Image, record.MIME = images[0].Content, images[0].MIME
	}
	if _, exists := record.Texts[theme]; !exists {
		text := service.renderer.themes[theme].text
		key := fmt.Sprint(record.Stars)
		record.Texts[theme] = selectedText{Description: text.Messages[key][rand.IntN(len(text.Messages[key]))], Tip: text.Tips[key][rand.IntN(len(text.Tips[key]))]}
	}
	if err = saveFortune(ctx, &record); err != nil {
		return nil, card, theme, err
	}
	card = Card{Username: record.DisplayName, Date: date, Stars: record.Stars, Description: record.Texts[theme].Description, Tip: record.Texts[theme].Tip, Image: delivery.Image{Content: record.Image, MIME: record.MIME}}

	// 3. 仅在结果落库后渲染；渲染或发送失败保留当日结果与原始原因。
	request, err := service.renderer.Build(theme, card)
	if err != nil {
		return nil, card, theme, err
	}
	image, err := render.Image(ctx, request)
	if err != nil {
		return nil, card, theme, fmt.Errorf("render fortune card: %w", err)
	}
	result, err := delivery.SendImages(ctx, []delivery.Image{{Content: image.ImageBytes, MIME: "image/png"}}, delivery.Options{AdapterID: adapter.AdapterID(), ForwardMode: values.String("forward_mode"), RevokeAfter: delay})
	return result, card, theme, err
}

// refresh 清理今天的个人、群或全局运势；权限检查与范围写操作共用同一入口。
func (service *service) refresh(ctx fortuneContext, scope, target string) (int64, error) {
	if err := checkFortune(ctx); err != nil {
		return 0, err
	}
	date, err := today(ctx.Config())
	if err != nil {
		return 0, err
	}
	key := DailyIdentity{Instance: ctx.Instance(), Session: ctx.Session(), Date: date}
	switch scope {
	case "user":
		if target == "" {
			target = ctx.User()
		}
		if (target != ctx.User() || !ctx.Config().Bool("fortune_allow_user_refresh")) && !ctx.Has(permission.Admin.Or(permission.ChatAdmin)) {
			return 0, &fortuneFailure{key: "fortune.admin_required", cause: errcode.PermissionDenied.New("fortune refresh requires administrator permission")}
		}
		key.User = target
		service.scope.RLock()
		defer service.scope.RUnlock()
		unlock := service.lockUser(UserIdentity{Instance: ctx.Instance(), User: target})
		defer unlock()
	case "group":
		if !ctx.IsGroup() {
			return 0, &fortuneFailure{key: "fortune.group_required", cause: errcode.FailedPrecondition.New("fortune group refresh requires a group conversation")}
		}
		if !ctx.Has(permission.Admin.Or(permission.ChatAdmin)) {
			return 0, &fortuneFailure{key: "fortune.admin_required", cause: errcode.PermissionDenied.New("fortune refresh requires administrator permission")}
		}
		service.scope.Lock()
		defer service.scope.Unlock()
	case "all":
		if !ctx.Has(permission.Admin) {
			return 0, &fortuneFailure{key: "fortune.core_admin_required", cause: errcode.PermissionDenied.New("global fortune refresh requires Core administrator permission")}
		}
		key = DailyIdentity{Date: date}
		service.scope.Lock()
		defer service.scope.Unlock()
	}
	return deleteFortunes(ctx, key)
}

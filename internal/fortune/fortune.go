package fortune

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"time"
	_ "time/tzdata" // 系统缺少时区资料时仍可使用配置的时区。

	"github.com/AlonaBot/AlonaBot/sdk/component"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/gallery"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/store"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/theme"
)

// starWeights 是零到七星的相对抽取权重。
var starWeights = [theme.StarLevels]int{100, 150, 200, 250, 150, 120, 70, 5}

// failure 是可以向用户说明的失败，key 指向对应文案。
type failure struct {
	key string
	err error
}

// Error 返回失败的英文原因。
func (f *failure) Error() string { return f.err.Error() }

// Unwrap 返回保留 SDK 错误码的原始错误。
func (f *failure) Unwrap() error { return f.err }

// service 执行运势业务，状态在同一插件实例的聊天入口和工具之间共享。
type service struct {
	gallery *gallery.Client
	locks   locker

	loadThemes sync.Once
	themes     *theme.Set
	themesErr  error
}

// drawing 是一次查看得到的当日结果。
type drawing struct {
	card  theme.Card
	theme string
	adult bool
}

// load 在首次使用时读取组件包内的主题，之后返回同一份结果或错误。
func (s *service) load(ctx context.Context) (*theme.Set, error) {
	s.loadThemes.Do(func() {
		dir := component.PackageDir(ctx)
		if dir == "" {
			s.themesErr = errors.New("fortune assets require a component package directory")
			return
		}
		s.themes, s.themesErr = theme.Load(os.DirFS(filepath.Join(dir, "assets")))
	})
	return s.themes, s.themesErr
}

// draw 返回 key 对应的当日运势，首次查看时抽取星级、主题、配图和文案。
// 星级在取图前保存，取图失败后重试仍是同一星级。name 为空时沿用已保存的显示名。
func (s *service) draw(ctx context.Context, values config.Config, key store.FortuneKey, name string) (drawing, error) {
	// 1. 先检查分级配置和主题资源，此时还没有写入和访问图源。
	adult, err := selectRating(values)
	if err != nil {
		return drawing{}, err
	}
	themes, err := s.load(ctx)
	if err != nil {
		return drawing{}, err
	}

	// 2. 读取或创建当日结果。锁保持到保存完成，刷新和偏好修改不会与取图交错。
	owner := store.UserKey{Instance: key.Instance, User: key.User}
	defer s.locks.user(owner)()
	pref, err := store.UserPreference(ctx, owner)
	if err != nil {
		return drawing{}, err
	}
	record, exists, err := store.Fortune(ctx, key)
	if err != nil {
		return drawing{}, err
	}
	if !exists {
		record = store.DailyFortune{FortuneKey: key, DisplayName: key.User, Stars: drawStars(), Texts: make(map[string]store.FortuneText)}
		if err = store.SaveFortune(ctx, &record); err != nil {
			return drawing{}, err
		}
	}
	if name != "" {
		record.DisplayName = name
	}
	// 配图尚未生成或被标签修改清除时，按当前配置重新决定分级。
	if len(record.Image) == 0 {
		record.Adult = adult
	}
	if record.Adult && (values.String("content_mode") == "sfw" || values.String("fortune_content_mode") == "sfw") {
		return drawing{}, &failure{"fortune.saved_r18", errcode.PermissionDenied.New("saved fortune contains an R18 picture that current settings no longer allow")}
	}

	// 3. 补齐主题、配图和文案，全部成功后一起保存。
	id, err := chooseTheme(themes, values, pref, &record)
	if err != nil {
		return drawing{}, err
	}
	if len(record.Image) == 0 {
		tags := gallery.SplitTags(values.String("fortune_tags"))
		if pref.TagsSet {
			tags = pref.Tags
		}
		images, err := s.gallery.Fetch(ctx, gallery.Request{Count: 1, Tags: tags, Adult: record.Adult})
		if err != nil {
			return drawing{}, fmt.Errorf("collect fortune picture: %w", err)
		}
		record.Image = images[0]
	}
	text, exists := record.Texts[id]
	if !exists {
		text.Description, text.Tip = themes.Pick(id, record.Stars)
		record.Texts[id] = text
	}
	if err = store.SaveFortune(ctx, &record); err != nil {
		return drawing{}, err
	}
	return drawing{
		card: theme.Card{
			Username: record.DisplayName, Date: key.Date, Stars: record.Stars,
			Description: text.Description, Tip: text.Tip, Image: record.Image,
		},
		theme: id, adult: record.Adult,
	}, nil
}

// refreshUser 清除 key 指定用户在该会话当天的运势，返回清除数量。
func (s *service) refreshUser(ctx context.Context, key store.FortuneKey) (int64, error) {
	defer s.locks.user(store.UserKey{Instance: key.Instance, User: key.User})()
	return store.DeleteFortunes(ctx, key)
}

// refreshAll 清除与 filter 非空字段匹配的全部运势，返回清除数量。
func (s *service) refreshAll(ctx context.Context, filter store.FortuneKey) (int64, error) {
	defer s.locks.all()()
	return store.DeleteFortunes(ctx, filter)
}

// today 返回配置时区的当前日期。
func today(values config.Config) (string, error) {
	zone, err := time.LoadLocation(values.String("fortune_timezone"))
	if err != nil {
		return "", fmt.Errorf("load fortune timezone: %w", err)
	}
	return time.Now().In(zone).Format(time.DateOnly), nil
}

// selectRating 按运势分级配置决定新配图是否为 R18，会话不允许 R18 时拒绝 r18 和 mix。
func selectRating(values config.Config) (bool, error) {
	mode := values.String("fortune_content_mode")
	if mode != "sfw" && values.String("content_mode") == "sfw" {
		return false, &failure{"fortune.rating_conflict", errcode.FailedPrecondition.Errorf("fortune_content_mode %s requires a conversation that allows R18 pictures", mode)}
	}
	return mode == "r18" || mode == "mix" && rand.IntN(2) == 1, nil
}

// drawStars 按 starWeights 抽取星级。
func drawStars() int {
	total := 0
	for _, weight := range starWeights {
		total += weight
	}
	selected := rand.IntN(total)
	stars := 0
	for selected >= starWeights[stars] {
		selected -= starWeights[stars]
		stars++
	}
	return stars
}

// chooseTheme 返回本次使用的主题，个人偏好优先于会话配置。
// 随机主题在当天首次抽取后写入 record，由调用方保存。
func chooseTheme(themes *theme.Set, values config.Config, pref store.Preference, record *store.DailyFortune) (string, error) {
	name := values.String("fortune_theme")
	if pref.Theme != "" {
		name = pref.Theme
	}
	id, ok := themes.Resolve(name)
	if !ok {
		return "", fmt.Errorf("unknown fortune theme %q", name)
	}
	if id != theme.Random {
		return id, nil
	}
	if record.RandomTheme != "" {
		return record.RandomTheme, nil
	}
	var candidates []string
	for _, name := range values.Strings("fortune_random_themes") {
		id, ok := themes.Resolve(name)
		if !ok || id == theme.Random {
			return "", fmt.Errorf("fortune_random_themes must name fixed themes, got %q", name)
		}
		candidates = append(candidates, id)
	}
	if len(candidates) == 0 {
		return "", errors.New("fortune_random_themes must not be empty")
	}
	record.RandomTheme = candidates[rand.IntN(len(candidates))]
	return record.RandomTheme, nil
}

package illustration

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/gallery"
)

const (
	safeMode  = "sfw"
	adultMode = "r18"
	mixedMode = "mix"
)

type requestError struct {
	key string
	max int
}

// Error 返回数量或分级校验失败的英文原因。
func (err *requestError) Error() string {
	if err.max > 0 {
		return fmt.Sprintf("picture count must be between 1 and %d", err.max)
	}
	return "this conversation does not allow R18 pictures"
}

// localized 按会话语言生成对应的数量或分级提示。
func (err *requestError) localized(ctx interface{ T(string, ...any) string }) string {
	if err.max > 0 {
		return ctx.T(err.key, "max", err.max)
	}
	return ctx.T(err.key)
}

// parseRequest 保留标签原文，将独立的 r18 标签解释为分级请求。
func parseRequest(count int, tags []string) gallery.Request {
	request := gallery.Request{Count: count}
	for _, raw := range tags {
		tag := strings.TrimSpace(raw)
		switch {
		case tag == "":
			continue
		case strings.EqualFold(tag, adultMode):
			request.Adult = true
		default:
			request.Tags = append(request.Tags, tag)
		}
	}
	return request
}

// resolve 按会话配置校验数量和分级，返回本次实际请求。
func resolve(request gallery.Request, values config.Config) (gallery.Request, error) {
	maxPictures := int(values.Int("max_pictures"))
	if request.Count < 1 || request.Count > maxPictures {
		return request, &requestError{key: "setu.invalid_count", max: maxPictures}
	}
	switch values.String("content_mode") {
	case safeMode:
		if request.Adult {
			return request, &requestError{key: "setu.r18_not_allowed"}
		}
	case adultMode:
		request.Adult = true
	case mixedMode:
		request.Adult = request.Adult || rand.IntN(2) == 1
	}
	return request, nil
}

// parseCount 解析短语中的数量，省略时为 1，无法解析时为 0。
func parseCount(text string) int {
	switch text {
	case "":
		return 1
	case "两":
		return 2
	case "十":
		return 10
	}
	for index, symbol := range []rune("零一二三四五六七八九") {
		if text == string(symbol) {
			return index
		}
	}
	count, err := strconv.Atoi(text)
	if err != nil {
		return 0
	}
	return count
}

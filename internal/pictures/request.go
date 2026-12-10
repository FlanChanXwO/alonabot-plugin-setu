package pictures

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"unicode"

	"github.com/AlonaBot/AlonaBot/sdk/config"
)

const (
	safeMode  = "sfw"
	adultMode = "r18"
	mixedMode = "mix"
)

type pictureRequest struct {
	count int
	tags  []string
	adult bool
}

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
func (err *requestError) localized(ctx pictureConversation) string {
	if err.max > 0 {
		return ctx.T(err.key, "max", err.max)
	}
	return ctx.T(err.key)
}

// splitTags 按空白和中英文分隔符拆分原始标签。
func splitTags(text string) []string {
	return strings.FieldsFunc(text, func(char rune) bool {
		return unicode.IsSpace(char) || char == ',' || char == '，' || char == '、'
	})
}

// parseRequest 保留标签原文，将独立的 r18 标签解释为分级请求。
func parseRequest(count int, tags []string) pictureRequest {
	request := pictureRequest{count: count}
	for _, raw := range tags {
		tag := strings.TrimSpace(raw)
		switch {
		case tag == "":
			continue
		case strings.EqualFold(tag, adultMode):
			request.adult = true
		default:
			request.tags = append(request.tags, tag)
		}
	}
	return request
}

// resolve 按会话 Profile 校验数量和分级，返回本次实际请求。
func (request pictureRequest) resolve(values config.Values) (pictureRequest, error) {
	maxPictures := int(values.Int("max_pictures"))
	if request.count < 1 || request.count > maxPictures {
		return request, &requestError{key: "setu.invalid_count", max: maxPictures}
	}
	switch values.String("content_mode") {
	case safeMode:
		if request.adult {
			return request, &requestError{key: "setu.r18_not_allowed"}
		}
	case adultMode:
		request.adult = true
	case mixedMode:
		request.adult = request.adult || rand.IntN(2) == 1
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

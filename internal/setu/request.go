package setu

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

var tagAliases = map[string]string{
	"loli": "萝莉", "roricon": "萝莉",
	"girl": "少女", "girls": "少女",
	"cat_ears": "猫耳", "nekomimi": "猫耳",
	"dog_ears": "狗耳", "inumimi": "狗耳",
	"long_hair": "长发", "short_hair": "短发",
	"twintails": "双马尾", "twin_tails": "双马尾",
	"pantyhose": "丝袜", "stockings": "丝袜",
	"white_stockings": "白丝", "white_pantyhose": "白丝",
	"black_stockings": "黑丝", "black_pantyhose": "黑丝",
	"swimsuit": "泳装", "mizugi": "泳装",
	"school_uniform": "校服", "seifuku": "校服",
}

type pictureRequest struct {
	count int
	tags  []string
	adult bool
}

type requestError struct {
	key string
	max int
}

func (err *requestError) Error() string {
	if err.max > 0 {
		return fmt.Sprintf("picture count must be between 1 and %d", err.max)
	}
	return "this conversation does not allow R18 pictures"
}

func (err *requestError) localized(ctx pictureConversation) string {
	if err.max > 0 {
		return ctx.T(err.key, "max", err.max)
	}
	return ctx.T(err.key)
}

func splitTags(text string) []string {
	return strings.FieldsFunc(text, func(char rune) bool {
		return unicode.IsSpace(char) || char == ',' || char == '，' || char == '、'
	})
}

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
			if canonical, ok := tagAliases[strings.ToLower(tag)]; ok {
				tag = canonical
			}
			request.tags = append(request.tags, tag)
		}
	}
	return request
}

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

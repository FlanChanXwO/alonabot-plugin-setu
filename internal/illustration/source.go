package illustration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/delivery"
)

const (
	catalogURL       = "https://api.lolicon.app/setu/v2?size=original&excludeAI=true&proxy=i.pximg.net"
	downloadCapacity = 3
	maxCatalogRounds = 3
)

type candidate struct {
	R18  bool `json:"r18"`
	URLs struct {
		Original string `json:"original"`
	} `json:"urls"`
}

// Source 查询固定图源，并为插件实例的全部请求共享 HTTP 客户端和下载额度。
type Source struct {
	client *http.Client
	// slots 由同一插件实例的所有请求共享，包括串行取图的请求。
	slots chan struct{}
}

// NewSource 创建拒绝重定向的图源客户端和实例共享的下载额度。
func NewSource() *Source {
	return &Source{
		client: &http.Client{
			// 目录和原图都使用固定源，重定向作为上游返回状态处理。
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		slots: make(chan struct{}, downloadCapacity),
	}
}

// Fetch 按原候选次序收集指定数量的图片，沿用已有补取规则并保留失败原因。
func (source *Source) Fetch(ctx context.Context, request Request) ([]delivery.Image, error) {
	count := request.Count
	pictures := make([]delivery.Image, 0, count)
	var failures []error
	for round := 0; round < maxCatalogRounds; round++ {
		missing := count - len(pictures)
		candidates, err := source.queryCatalog(ctx, missing, request.Tags, request.Adult)
		if err != nil {
			return nil, errors.Join(append(failures, err)...)
		}
		// 目录按 num 返回候选；多余条目无需下载。
		candidates = candidates[:min(missing, len(candidates))]
		batch, err := source.downloadBatch(ctx, candidates, request.Adult, count > 2)
		if err != nil {
			return nil, errors.Join(append(failures, err)...)
		}
		for _, result := range batch {
			if result.err != nil {
				failures = append(failures, result.err)
				continue
			}
			pictures = append(pictures, result.picture)
		}
		if len(pictures) == count {
			return pictures, nil
		}
	}
	return nil, fmt.Errorf("collected %d of %d pictures after %d rounds: %w",
		len(pictures), count, maxCatalogRounds, errors.Join(append(failures, errors.New("not enough usable pictures"))...))
}

// queryCatalog 按数量、原始标签和实际分级查询固定图源，保留响应与解码错误。
func (source *Source) queryCatalog(ctx context.Context, count int, tags []string, adult bool) (out []candidate, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, catalogURL, nil)
	if err != nil {
		return nil, err
	}
	query := request.URL.Query()
	query.Set("num", strconv.Itoa(count))
	rating := "0"
	if adult {
		rating = "1"
	}
	query.Set("r18", rating)
	for _, tag := range tags {
		query.Add("tag", tag)
	}
	request.URL.RawQuery = query.Encode()
	response, err := source.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("request picture catalog: %w", err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusOK {
		return nil, responseError("request picture catalog", response)
	}
	var result struct {
		Error string      `json:"error"`
		Data  []candidate `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode picture catalog: %w", err)
	}
	if result.Error != "" {
		return nil, fmt.Errorf("picture catalog: %s", result.Error)
	}
	return result.Data, nil
}

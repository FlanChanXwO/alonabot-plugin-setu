// Package pictures 从固定目录读取候选插画，并取得通过校验的原图。
package pictures

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

// Picture 保存可上传的原图字节与从内容检测出的媒体类型。
type Picture struct {
	Content []byte
	MIME    string
}

// candidate 读取目录响应中的分级标记和原图地址。
type candidate struct {
	R18  bool `json:"r18"`
	URLs struct {
		Original string `json:"original"`
	} `json:"urls"`
}

// Source 管理一个插件实例使用的 HTTP 客户端与共享下载队列。
type Source struct {
	client *http.Client
	// slots 由同一插件实例的所有请求共享，包括串行取图的请求。
	slots chan struct{}
}

// New 创建限制并发、拒绝重定向的图源。
//
// 返回：独立的图源；同一插件实例的请求应复用它。
func New() *Source {
	return &Source{
		client: &http.Client{
			// 目录和原图都使用固定源，重定向作为上游返回状态处理。
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		slots: make(chan struct{}, downloadCapacity),
	}
}

// Collect 获取指定数量的原图，仅为缺少的图片重新取候选。
//
// 参数：
//   - ctx：控制目录请求与下载的取消。
//   - count：已按配置验证的请求数量。
//
// 返回：全部原图（按候选顺序）；上游失败、取消或三轮后仍不足时返回错误而不交付部分图片。
func (source *Source) Collect(ctx context.Context, count int) ([]Picture, error) {
	pictures := make([]Picture, 0, count)
	var failures []error
	for round := 0; round < maxCatalogRounds; round++ {
		missing := count - len(pictures)
		candidates, err := source.random(ctx, missing)
		if err != nil {
			return nil, errors.Join(append(failures, err)...)
		}
		// 目录按 num 返回候选；多余条目无需下载。
		candidates = candidates[:min(missing, len(candidates))]
		batch, err := source.downloadBatch(ctx, candidates, count > 2)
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

// random 向目录请求非成人、排除 AI 的原图候选。
//
// 参数：
//   - ctx：请求上下文。
//   - count：本轮缺少的张数。
//
// 返回：目录返回的候选；请求、解码或目录报告失败时返回错误。
func (source *Source) random(ctx context.Context, count int) (out []candidate, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, catalogURL+"&num="+strconv.Itoa(count), nil)
	if err != nil {
		return nil, err
	}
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

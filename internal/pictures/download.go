package pictures

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// downloadResult 记录单个候选对应的原图或失败原因。
type downloadResult struct {
	picture Picture
	err     error
}

// downloadBatch 下载一批候选并保持目录顺序。
//
// 参数：
//   - ctx：控制本批下载的取消。
//   - candidates：目录返回的有序候选。
//   - parallel：是否同时使用多个下载名额。
//
// 返回：各候选的结果；取消、限流或上游服务错误会终止整批并返回错误。
func (source *Source) downloadBatch(ctx context.Context, candidates []candidate, parallel bool) ([]downloadResult, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	workers := 1
	if parallel {
		workers = min(downloadCapacity, len(candidates))
	}
	results := make([]downloadResult, len(candidates))
	queue := make(chan int, len(candidates))
	for index := range candidates {
		queue <- index
	}
	close(queue)
	work := func() {
		for index := range queue {
			if ctx.Err() != nil {
				return
			}
			picture, err := source.download(ctx, candidates[index])
			var status *httpStatusError
			if errors.As(err, &status) && (status.code >= 500 || status.code == http.StatusTooManyRequests) {
				cancel(err)
				return
			}
			results[index] = downloadResult{picture, err}
		}
	}
	if workers <= 1 {
		work()
	} else {
		var group sync.WaitGroup
		for range workers {
			group.Go(work)
		}
		group.Wait()
	}
	// 用候选次序组装结果，下载完成顺序不会改变节点顺序。
	return results, context.Cause(ctx)
}

// download 先检查分级和原图来源，再下载并检查实际内容类型。
//
// 参数：
//   - ctx：控制等待下载名额和请求的取消。
//   - entry：目录中的单个候选。
//
// 返回：可上传的原图；分级、来源、请求或媒体校验失败时返回错误。
func (source *Source) download(ctx context.Context, entry candidate) (out Picture, err error) {
	if entry.R18 {
		return Picture{}, errors.New("catalog returned an adult picture with r18=0")
	}
	link, err := url.Parse(entry.URLs.Original)
	if err != nil {
		return Picture{}, fmt.Errorf("parse original picture URL: %w", err)
	}
	if link.Scheme != "https" || link.Host != imageHost || link.User != nil {
		return Picture{}, errors.New("original picture URL must use the configured HTTPS image host")
	}
	select {
	case source.slots <- struct{}{}:
		defer func() { <-source.slots }()
	case <-ctx.Done():
		return Picture{}, context.Cause(ctx)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, link.String(), nil)
	if err != nil {
		return Picture{}, err
	}
	// Pixiv 原图要求来源头；直接用经验证的字节发送，适配器无需访问此链接。
	request.Header.Set("Referer", "https://www.pixiv.net/")
	response, err := source.client.Do(request)
	if err != nil {
		return Picture{}, fmt.Errorf("download original picture: %w", err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusOK {
		return Picture{}, responseError("download original picture", response)
	}
	content, err := io.ReadAll(response.Body)
	if err != nil {
		return Picture{}, fmt.Errorf("read original picture: %w", err)
	}
	mime := http.DetectContentType(content)
	if !strings.HasPrefix(mime, "image/") {
		return Picture{}, fmt.Errorf("original picture response contains %s", mime)
	}
	return Picture{Content: content, MIME: mime}, nil
}

// httpStatusError 保留状态码，供下载层区分单张失效和整批中止。
type httpStatusError struct {
	code int
	err  error
}

// Error 提供上游请求的失败信息。
//
// 返回：操作名、HTTP 状态与响应正文组成的错误文本。
func (err *httpStatusError) Error() string { return err.err.Error() }

// Unwrap 暴露上游错误链。
//
// 返回：状态错误包装的原始错误。
func (err *httpStatusError) Unwrap() error { return err.err }

// responseError 读取上游错误响应，保留状态码与读取失败的原因。
//
// 参数：
//   - operation：失败的操作名。
//   - response：由调用方负责关闭的 HTTP 响应。
//
// 返回：包含状态码、正文及读取错误（如有）的错误。
func responseError(operation string, response *http.Response) error {
	status := &httpStatusError{code: response.StatusCode}
	body, err := io.ReadAll(response.Body)
	status.err = fmt.Errorf("%s: HTTP %d: %s", operation, status.code, body)
	if err != nil {
		status.err = errors.Join(status.err, fmt.Errorf("read error response: %w", err))
	}
	return status
}

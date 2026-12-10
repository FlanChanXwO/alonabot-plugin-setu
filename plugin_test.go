package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/AlonaBot/AlonaBot/plugintest"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

type fixtureTransport struct {
	origin *url.URL
	base   http.RoundTripper
}

// RoundTrip 将已知平台或图源的请求送到本地夹具。
//
// 参数：
//   - request：待发送的 HTTP 请求。
//
// 返回：实际传输的响应或错误；其他主机沿用原传输。
func (f fixtureTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host != "api.github.com" && request.URL.Host != "api.lolicon.app" && request.URL.Host != "i.pximg.net" {
		return f.base.RoundTrip(request)
	}
	local := request.Clone(request.Context())
	local.URL.Scheme, local.URL.Host = f.origin.Scheme, f.origin.Host
	return f.base.RoundTrip(local)
}

// redirectFixture 在用例期间重定向外部依赖的 HTTP 请求，并在清理时还原。
//
// 参数：
//   - t：当前测试。
//   - server：接收请求的本地服务器。
func redirectFixture(t *testing.T, server *httptest.Server) {
	t.Helper()
	origin, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	previous := http.DefaultTransport
	http.DefaultTransport = fixtureTransport{origin, previous}
	t.Cleanup(func() { http.DefaultTransport = previous })
}

// fixtureSource 建立本地图源，构建待测插件。
//
// 参数：
//   - t：控制夹具生命周期的测试。
//   - handler：目录和原图的 HTTP 处理函数。
//
// 返回：通过公开入口创建的插件。
func fixtureSource(t *testing.T, handler http.HandlerFunc) *sdk.Plugin {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	redirectFixture(t, server)
	return New()
}

type candidate struct {
	URLs struct {
		Original string `json:"original"`
	} `json:"urls"`
}

// writeCatalog 写出包含指定原图的目录响应。
//
// 参数：
//   - w：目录请求的响应。
//   - paths：按候选顺序排列的原图路径。
func writeCatalog(w http.ResponseWriter, paths ...string) {
	entries := make([]candidate, 0, len(paths))
	for _, path := range paths {
		var entry candidate
		entry.URLs.Original = "https://i.pximg.net/" + path
		entries = append(entries, entry)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": entries})
}

// requirePictures 验证单次发送的原图数量、受管引用和转发形态。
//
// 参数：
//   - t：当前测试。
//   - result：Core 对本条短语的处理结果。
//   - count：预期的图片数。
//   - forwarded：是否应使用一张图一个节点的合并转发。
func requirePictures(t *testing.T, result plugintest.Result, count int, forwarded bool) {
	t.Helper()
	if len(result.Sends) != 1 {
		t.Fatalf("expected one send, got %+v", result.Sends)
	}
	chain := result.Sends[0].Chain
	if forwarded {
		if len(chain) != 1 {
			t.Fatalf("expected one forward segment, got %v", chain)
		}
		forward, ok := chain[0].(message.ForwardSegment)
		if !ok || len(forward.Items) != count {
			t.Fatalf("expected %d forward nodes, got %v", count, chain)
		}
		chain = nil
		for _, node := range forward.Items {
			if len(node.Chain) != 1 {
				t.Fatalf("expected one image per node, got %v", node.Chain)
			}
			chain = append(chain, node.Chain...)
		}
	}
	if len(chain) != count {
		t.Fatalf("expected %d pictures, got %v", count, chain)
	}
	for _, segment := range chain {
		if image, ok := segment.(message.ImageSegment); !ok || image.Source.MediaRef == "" {
			t.Fatalf("expected managed picture, got %v", segment)
		}
	}
}

// testRoutesThroughCore 验证取图短语、张数限制和不同平台的发送方式。
//
// 参数：
//   - t：使用真实 Core 和测试适配器运行的测试。
func testRoutesThroughCore(t *testing.T) {
	for _, test := range []struct {
		mode, platform string
		inputs         []string
		counts         []int
		forwarded      []bool
	}{
		{"", "onebot11", []string{"来份色图", "来1份色图", "来二份色图", "来三份色图"}, []int{1, 1, 2, 3}, []bool{false, false, false, false}},
		{"multi", "onebot11", []string{"来份色图", "来两份色图"}, []int{1, 2}, []bool{false, true}},
		{"always", "onebot11", []string{"来份色图", "来三份色图"}, []int{1, 3}, []bool{true, true}},
		{"always", "telegram", []string{"来三份色图"}, []int{3}, []bool{false}},
	} {
		t.Run(test.platform+"/"+test.mode, func(t *testing.T) {
			source := fixtureSource(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/setu/v2" {
					if query := r.URL.Query(); query.Get("r18") != "0" || query.Get("excludeAI") != "true" || query.Get("size") != "original" {
						t.Errorf("unexpected catalog filters: %v", query)
					}
					n, _ := strconv.Atoi(r.URL.Query().Get("num"))
					paths := make([]string, n)
					for index := range paths {
						paths[index] = "original-" + strconv.Itoa(index)
					}
					writeCatalog(w, paths...)
					return
				}
				if r.Referer() != "https://www.pixiv.net/" {
					http.Error(w, "missing referer", http.StatusForbidden)
					return
				}
				_ = png.Encode(w, image.NewRGBA(image.Rect(0, 0, 1, 1)))
			})
			plugin := source
			builder := plugintest.New(t).Plugin(plugin).Adapter(test.platform)
			if test.mode != "" {
				builder.Config(plugin, fmt.Sprintf(`{"forward_mode":%q}`, test.mode))
			}
			harness := builder.Start()
			user := plugintest.User{ID: "alice"}
			chat := plugintest.Private(user.ID)
			for index, input := range test.inputs {
				requirePictures(t, harness.Text(chat, user, input), test.counts[index], test.forwarded[index])
			}
			if result := harness.Text(chat, user, "/setu"); len(result.Sends) != 0 || len(result.Outcomes) != 0 {
				t.Fatalf("legacy command still registered: %+v", result)
			}
			harness.Text(chat, user, "来11份色图").RequireReply(t, "一次可以请求 1 到 10 张色图。")
		})
	}
}

// testFailuresThroughCore 验证失效原图的补取、分级过滤和失败提示。
//
// 参数：
//   - t：使用本地图源的集成测试。
func testFailuresThroughCore(t *testing.T) {
	for _, test := range []struct {
		scenario string
		rounds   int32
		success  bool
	}{
		{"replace", 2, true},
		{"exhaust", 3, false},
		{"adult candidate", 3, false},
		{"catalog 503", 1, false},
		{"image 503", 1, false},
		{"send fails", 1, false},
	} {
		t.Run(test.scenario, func(t *testing.T) {
			var rounds atomic.Int32
			source := fixtureSource(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/setu/v2":
					round := rounds.Add(1)
					if test.scenario == "catalog 503" {
						http.Error(w, "catalog unavailable", http.StatusServiceUnavailable)
						return
					}
					if got := r.URL.Query().Get("num"); got != "1" && (round != 1 || test.scenario != "replace" || got != "2") {
						t.Errorf("unexpected catalog num %q at round %d", got, round)
					}
					switch {
					case test.scenario == "adult candidate":
						_, _ = fmt.Fprint(w, `{"data":[{"r18":true,"urls":{"original":"https://i.pximg.net/forbidden"}}]}`)
					case test.scenario == "replace" && round == 1:
						writeCatalog(w, "good", "missing")
					case test.scenario == "exhaust":
						writeCatalog(w, "html")
					case test.scenario == "image 503":
						writeCatalog(w, "unavailable")
					default:
						writeCatalog(w, "good")
					}
				case "/forbidden":
					t.Error("downloaded an adult candidate")
				case "/good":
					_ = png.Encode(w, image.NewRGBA(image.Rect(0, 0, 1, 1)))
				case "/missing":
					http.NotFound(w, r)
				case "/unavailable":
					http.Error(w, "image CDN unavailable", http.StatusServiceUnavailable)
				case "/html":
					_, _ = fmt.Fprint(w, "<html>not an image</html>")
				}
			})
			var failedSends atomic.Int32
			harness := plugintest.New(t).Plugin(source).Operations(plugintest.Behavior{
				Send: func(_ context.Context, call plugintest.Call) (*message.SendResult, *errcode.Error) {
					if test.scenario == "send fails" && call.Chain.Text() == "" {
						failedSends.Add(1)
						return nil, errcode.Unavailable.New("platform rejected pictures")
					}
					return call.SendResult, nil
				},
			}).Start()
			user := plugintest.User{ID: "alice"}
			chat := plugintest.Private(user.ID)
			if test.success {
				requirePictures(t, harness.Text(chat, user, "来二份色图"), 2, false)
			} else {
				result := harness.Text(chat, user, "来份色图")
				if test.scenario == "send fails" {
					if len(result.Sends) != 2 || result.Sends[0].Err == nil || result.Sends[1].Err != nil {
						t.Fatalf("expected a rejected send and one successful notice: %+v", result.Sends)
					}
					result.Sends = result.Sends[1:]
				}
				if len(result.Sends) != 1 || result.Sends[0].Err != nil || result.Sends[0].Text() != "这次没能发出色图，请稍后再试。" {
					t.Fatalf("failure notice: %+v", result)
				}
				failed := false
				for _, outcome := range result.Outcomes {
					failed = failed || outcome.Err != nil
				}
				if !failed {
					t.Fatal("original failure was lost")
				}
			}
			if got := rounds.Load(); got != test.rounds {
				t.Fatalf("catalog rounds = %d, want %d", got, test.rounds)
			}
			if test.scenario == "send fails" && failedSends.Load() != 1 {
				t.Fatalf("attempted image sends = %d, want 1", failedSends.Load())
			}
		})
	}
}

// testConfiguredPictureLimitThroughCore 验证超限请求不访问图源，等于上限可正常取图。
//
// 参数：
//   - t：使用自定义图片数量上限的测试。
func testConfiguredPictureLimitThroughCore(t *testing.T) {
	var requests atomic.Int32
	source := fixtureSource(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path == "/setu/v2" {
			if got := r.URL.Query().Get("num"); got != "2" {
				t.Errorf("catalog num = %q, want 2", got)
			}
			writeCatalog(w, "first", "second")
			return
		}
		_ = png.Encode(w, image.NewRGBA(image.Rect(0, 0, 1, 1)))
	})
	plugin := source
	harness := plugintest.New(t).Plugin(plugin).Config(plugin, `{"max_pictures":2}`).Start()
	user := plugintest.User{ID: "alice"}
	chat := plugintest.Private(user.ID)
	harness.Text(chat, user, "来三份色图").RequireReply(t, "一次可以请求 1 到 2 张色图。")
	if got := requests.Load(); got != 0 {
		t.Fatalf("above-limit request contacted upstream %d times", got)
	}
	requirePictures(t, harness.Text(chat, user, "来二份色图"), 2, false)
}

// TestSetu 通过公开 New、真实 Core 与媒体 RPC 验证取图、转发、限额和失败通知。
//
// 参数：
//   - t：运行取图集成测试的入口。
func TestSetu(t *testing.T) {
	t.Run("routes", testRoutesThroughCore)
	t.Run("failures", testFailuresThroughCore)
	t.Run("configured limit", testConfiguredPictureLimitThroughCore)
}

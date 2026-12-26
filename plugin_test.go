package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/plugintest"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

type fixtureTransport struct {
	origin *url.URL
	base   http.RoundTripper
}

// RoundTrip 将已知平台或图源请求重定向到本地夹具，其余沿用原传输。
func (f fixtureTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host != "api.github.com" && request.URL.Host != "api.lolicon.app" && request.URL.Host != "i.pximg.net" {
		return f.base.RoundTrip(request)
	}
	local := request.Clone(request.Context())
	local.URL.Scheme, local.URL.Host = f.origin.Scheme, f.origin.Host
	return f.base.RoundTrip(local)
}

// redirectFixture 在测试期间替换 HTTP 传输，并在清理时恢复。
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

// fixtureSource 建立本地图源后通过公开 New 创建插件。
func fixtureSource(t *testing.T, handler http.HandlerFunc) *sdk.Plugin {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	redirectFixture(t, server)
	return New()
}

type candidate struct {
	R18  bool `json:"r18"`
	URLs struct {
		Original string `json:"original"`
	} `json:"urls"`
}

// writeCatalog 输出普通图片目录响应，沿用传入路径的次序。
func writeCatalog(w http.ResponseWriter, paths ...string) {
	writeRatedCatalog(w, false, paths...)
}

// writeRatedCatalog 输出指定分级和图片路径的目录响应。
func writeRatedCatalog(w http.ResponseWriter, adult bool, paths ...string) {
	entries := make([]candidate, 0, len(paths))
	for _, path := range paths {
		entry := candidate{R18: adult}
		entry.URLs.Original = "https://i.pximg.net/" + path
		entries = append(entries, entry)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": entries})
}

// requirePictures 核对发送图片数量、受管引用和合并转发形态。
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

// testRoutesThroughCore 通过真实 Core 验证取图短语、数量及不同平台发送方式。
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
			harness.Text(chat, user, "来11份色图").RequireReply(t, "Request between 1 and 10 pictures at a time.")
		})
	}
}

// testFailuresThroughCore 验证图源补取、失败提示和原始错误保留。
func testFailuresThroughCore(t *testing.T) {
	for _, test := range []struct {
		scenario string
		rounds   int32
		success  bool
	}{
		{"replace", 2, true},
		{"exhaust", 3, false},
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
					case test.scenario == "replace" && round == 1:
						writeCatalog(w, "good", "missing")
					case test.scenario == "exhaust":
						writeCatalog(w, "html")
					case test.scenario == "image 503":
						writeCatalog(w, "unavailable")
					default:
						writeCatalog(w, "good")
					}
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
				if len(result.Sends) != 1 || result.Sends[0].Err != nil || result.Sends[0].Text() != "The pictures could not be sent. Try again later." {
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

// testConfiguredPictureLimitThroughCore 验证超限请求在访问图源前拒绝，等于上限时正常发送。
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
	harness.Text(chat, user, "来三份色图").RequireReply(t, "Request between 1 and 2 pictures at a time.")
	if got := requests.Load(); got != 0 {
		t.Fatalf("above-limit request contacted upstream %d times", got)
	}
	requirePictures(t, harness.Text(chat, user, "来二份色图"), 2, false)
}

// TestSetu 通过公开 New、真实 Core 与媒体 RPC 验证取图、转发、限额和失败通知。
func TestSetu(t *testing.T) {
	t.Run("routes", testRoutesThroughCore)
	t.Run("failures", testFailuresThroughCore)
	t.Run("configured limit", testConfiguredPictureLimitThroughCore)
	t.Run("revocation", testRevocationThroughCore)
	t.Run("fortune", testFortuneThroughCore)
}

// manage 向测试 Core 的管理入口发送请求，核对状态并读取结果。
func manage(t *testing.T, harness *plugintest.Harness, method, path, body string, output any) {
	t.Helper()
	client := harness.DebugClient()
	request, err := http.NewRequestWithContext(t.Context(), method, client.URL+path, bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Host = client.Host
	request.Header.Set("Authorization", "Bearer "+client.Token)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close management response: %v", err)
		}
	}()
	if response.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(response.Body)
		t.Fatalf("%s %s: %s: %s", method, path, response.Status, raw)
	}
	if output != nil {
		if err := json.NewDecoder(response.Body).Decode(output); err != nil {
			t.Fatal(err)
		}
	}
}

// ratedSource 建立按实际请求分级返回图片的本地图源，并记录请求参数。
func ratedSource(t *testing.T, requests chan<- url.Values) *sdk.Plugin {
	t.Helper()
	return fixtureSource(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/setu/v2" {
			_ = png.Encode(w, image.NewRGBA(image.Rect(0, 0, 1, 1)))
			return
		}
		query := r.URL.Query()
		requests <- query
		count, err := strconv.Atoi(query.Get("num"))
		if err != nil || count < 1 || count > 10 {
			http.Error(w, "invalid picture count", http.StatusBadRequest)
			return
		}
		paths := make([]string, count)
		for i := range paths {
			paths[i] = fmt.Sprintf("image-%d", i)
		}
		writeRatedCatalog(w, query.Get("r18") == "1", paths...)
	})
}

// requireCatalogRequest 核对图源收到的数量、分级与原始标签。
func requireCatalogRequest(t *testing.T, requests <-chan url.Values, rating, count string, tags ...string) {
	t.Helper()
	select {
	case query := <-requests:
		if query.Get("r18") != rating || query.Get("num") != count || !slices.Equal(query["tag"], tags) {
			t.Fatalf("catalog query = %v, want rating %s, count %s, tags %v", query, rating, count, tags)
		}
	default:
		t.Fatal("expected a catalog request")
	}
}

// testRevocationThroughCore 验证按实际分级登记撤回任务，部分发送只撤回已确认的消息。
func testRevocationThroughCore(t *testing.T) {
	requests := make(chan url.Values, 4)
	source := ratedSource(t, requests)
	clock := plugintest.NewClock(time.Now())
	harness := plugintest.New(t).Plugin(source).Config(source, `{"content_mode":"sfw","auto_revoke_scope":"r18","auto_revoke_delay":30}`).
		AllowedInstances(source, "test").
		Capabilities("message.send", "message.image", "message.album", "message.delete", "media.read").WithClock(clock).
		Operations(plugintest.Behavior{
			Send: func(_ context.Context, call plugintest.Call) (*message.SendResult, *errcode.Error) {
				result := call.SendResult
				if len(call.Chain) != 2 {
					return result, nil
				}
				failure := errcode.Unavailable.New("second picture rejected")
				result.Status = message.SendPartial
				result.PartResults[0].SegmentIndexes = []uint32{0}
				result.PartResults = append(result.PartResults, message.PartResult{
					PartIndex: 1, SegmentIndexes: []uint32{1}, Status: message.PartRejected, Error: failure,
				})
				return result, failure
			},
		}).Start()
	member := plugintest.User{ID: "alice"}
	sfw := plugintest.Private(member.ID)
	requirePictures(t, harness.Text(sfw, member, "来份色图"), 1, false)
	requireCatalogRequest(t, requests, "0", "1")
	var profile struct{ ID string }
	manage(t, harness, "POST", "/api/v1/profiles", `{"name":"Setu adult","color":"teal"}`, &profile)
	manage(t, harness, "PATCH", "/api/v1/profiles/"+profile.ID+"/plugins/alonabot-plugin-setu", `{"overrides":{"content_mode":"r18"}}`, nil)
	manage(t, harness, "PUT", "/api/v1/profiles/assignments/sessions", fmt.Sprintf(`{"session":"test:group:adult","profile":%q}`, profile.ID), nil)
	result := harness.Text(plugintest.Group("adult"), member, "来两份色图")
	requireCatalogRequest(t, requests, "1", "2")
	if len(result.Sends) != 2 || result.Sends[0].Result == nil || result.Sends[0].Result.Status != message.SendPartial {
		t.Fatalf("expected a partial send and a failure notice: %+v", result)
	}
	receipt := result.Sends[0].Result

	// 先推进到两个请求都已到期，再按平台回执核对实际撤回目标。
	before := len(harness.Calls())
	clock.Advance(time.Minute)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	calls, err := harness.WaitCalls(ctx, before+1)
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != before+1 {
		t.Fatalf("expected one revocation, received %+v", calls[before:])
	}
	last := calls[before]
	if last.Operation != "message.delete" || last.To != result.Sends[0].To || last.Err != nil ||
		!slices.Equal(last.MessageIDs, receipt.PlatformMessageIDs) {
		t.Fatalf("unexpected revocation: %+v", last)
	}
}

// testFortuneThroughCore 验证当日运势落库后不再取图、刷新需要管理员，以及收紧分级后不再使用已保存的 R18 配图。
// 测试 Core 没有配置渲染服务，查看会停在渲染一步，此前的结果应已保存。
func testFortuneThroughCore(t *testing.T) {
	const unrendered = "The fortune card could not be rendered. Ask an administrator to check the rendering settings in Core and the h2i service."
	requests := make(chan url.Values, 4)
	source := ratedSource(t, requests)
	harness := plugintest.New(t).Plugin(source).Config(source, `{"content_mode":"mix","fortune_content_mode":"r18"}`).Admin("admin").Start()
	member, admin := plugintest.User{ID: "alice"}, plugintest.User{ID: "admin"}
	chat := plugintest.Group("fortune")
	requireNotice := func(input, want string) {
		t.Helper()
		result := harness.Text(chat, member, input)
		if len(result.Sends) != 1 || result.Sends[0].Text() != want || len(result.Outcomes) != 1 || result.Outcomes[0].Err == nil {
			t.Fatalf("%s: got %+v, want one failure notice %q", input, result, want)
		}
	}

	requireNotice("/jrys", unrendered)
	requireCatalogRequest(t, requests, "1", "1")
	requireNotice("今日运势", unrendered)
	requireNotice("/刷新运势", "An administrator is required to refresh this fortune.")
	if len(requests) != 0 {
		t.Fatal("saved fortune requested another picture")
	}

	var profile struct{ ID string }
	manage(t, harness, "POST", "/api/v1/profiles", `{"name":"Setu safe","color":"teal"}`, &profile)
	manage(t, harness, "PATCH", "/api/v1/profiles/"+profile.ID+"/plugins/alonabot-plugin-setu", `{"overrides":{"fortune_content_mode":"sfw"}}`, nil)
	manage(t, harness, "PUT", "/api/v1/profiles/assignments/sessions", fmt.Sprintf(`{"session":"test:group:fortune","profile":%q}`, profile.ID), nil)
	requireNotice("/jrys", "Your saved fortune contains R18 content. Refresh it before viewing with the current SFW settings.")

	refresh := message.Chain{message.Text("/刷新运势 "), message.Mention(member.ID)}
	harness.Message(chat, admin, refresh).RequireReply(t, "Cleared 1 daily fortunes. View again to draw a new result.")
	requireNotice("/jrys", unrendered)
	requireCatalogRequest(t, requests, "0", "1")
}

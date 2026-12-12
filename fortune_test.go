package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/AlonaBot/AlonaBot/plugintest"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
)

type renderedFortune struct {
	HTML    string `json:"html"`
	Engine  string `json:"engine"`
	Options struct {
		Width int `json:"viewport_width"`
	} `json:"options"`
}

// fortuneFixture 通过 TLS 替身获取插画；保留标准 HTTP transport 以运行 SDK 渲染客户端。
func fortuneFixture(t *testing.T, requests chan<- url.Values) *sdk.Plugin {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/setu/v2" {
			requests <- r.URL.Query()
			writeRatedCatalog(w, r.URL.Query().Get("r18") == "1", "daily-image")
			return
		}
		if err := png.Encode(w, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
			t.Errorf("encode fixture image: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	previous := http.DefaultTransport
	transport := previous.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	transport.TLSClientConfig.ServerName = server.Certificate().DNSNames[0]
	origin, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	dial := transport.DialContext
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		if host == "api.github.com" || host == "api.lolicon.app" || host == "i.pximg.net" {
			address = origin.Host
		}
		return dial(ctx, network, address)
	}
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = previous; transport.CloseIdleConnections() })
	return New()
}

// fortuneRendererFixture 记录真实 SDK 渲染请求，使用合成 PNG 隔离平台与浏览器依赖。
func fortuneRendererFixture(t *testing.T, renders chan<- renderedFortune, fail *atomic.Bool) *httptest.Server {
	t.Helper()
	var imageBytes bytes.Buffer
	if err := png.Encode(&imageBytes, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/render" {
			http.NotFound(w, r)
			return
		}
		var request renderedFortune
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode render request: %v", err)
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		renders <- request
		if fail.Load() {
			http.Error(w, "fixture renderer unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("X-Render-Width", "2")
		w.Header().Set("X-Render-Height", "2")
		w.Header().Set("X-Render-Engine", "chromium")
		w.Header().Set("X-Render-Duration", "1ms")
		if _, err := w.Write(imageBytes.Bytes()); err != nil {
			t.Errorf("write render fixture: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

// takeFortuneRender 取出本次渲染请求，验证实际使用 Chromium 和完整 HTML。
func takeFortuneRender(t *testing.T, renders <-chan renderedFortune) renderedFortune {
	t.Helper()
	select {
	case result := <-renders:
		if result.Engine != "chromium" || !strings.Contains(result.HTML, "<!DOCTYPE html>") {
			t.Fatalf("unexpected render request: %+v", result)
		}
		return result
	default:
		t.Fatal("no fortune render request")
		return renderedFortune{}
	}
}

// TestFortune 通过公开入口和真实 Core 验证每日持久结果、偏好、刷新与失败保留。
func TestFortune(t *testing.T) {
	requests := make(chan url.Values, 32)
	renders := make(chan renderedFortune, 32)
	var failed atomic.Bool
	plugin := fortuneFixture(t, requests)
	renderer := fortuneRendererFixture(t, renders, &failed)
	harness := plugintest.New(t).Plugin(plugin).Config(plugin, `{"fortune_theme":"minimal","fortune_allow_user_refresh":true}`).Start()
	manage(t, harness, "PUT", "/api/v2/core/render", `{"endpoint":"`+renderer.URL+`"}`, nil)
	member := plugintest.User{ID: "alice", Name: "阿罗娜<script>"}
	chat := plugintest.Private(member.ID)

	requirePictures(t, harness.Text(chat, member, "jrys"), 1, false)
	first := takeFortuneRender(t, renders)
	requireCatalogRequest(t, requests, "0", "1")
	if first.Options.Width != 488 || !strings.Contains(first.HTML, "&lt;script&gt;") {
		t.Fatalf("name escaping or viewport failed: %s", first.HTML)
	}
	requirePictures(t, harness.Text(chat, member, "/jrys"), 1, false)
	second := takeFortuneRender(t, renders)
	if first.HTML != second.HTML {
		t.Fatal("same-day result changed")
	}
	select {
	case query := <-requests:
		t.Fatalf("repeated fortune fetched another image: %v", query)
	default:
	}

	// 重启组件后仍从受管数据库取得同一日结果。
	manage(t, harness, "POST", "/api/v2/packages/restart", `{"id":"alonabot-plugin-setu"}`, nil)
	requirePictures(t, harness.Text(chat, member, "jrys"), 1, false)
	restarted := takeFortuneRender(t, renders)
	if restarted.HTML != first.HTML {
		t.Fatal("component restart changed the daily result")
	}
	select {
	case query := <-requests:
		t.Fatalf("restart fetched another image: %v", query)
	default:
	}

	// 1. 主题切换保持星级和配图；个人偏好跨会话共享。
	harness.Text(chat, member, "/运势偏好 主题 蔚蓝档案")
	requirePictures(t, harness.Text(chat, member, "今日运势"), 1, false)
	arona := takeFortuneRender(t, renders)
	if !strings.Contains(arona.HTML, "ba-shittim-card") {
		t.Fatal("theme preference was not applied")
	}
	select {
	case query := <-requests:
		t.Fatalf("theme switch fetched another image: %v", query)
	default:
	}
	group := plugintest.Group("daily-group")
	requirePictures(t, harness.Text(group, member, "jrys"), 1, false)
	another := takeFortuneRender(t, renders)
	if !strings.Contains(another.HTML, "ba-shittim-card") {
		t.Fatal("theme preference did not cross conversations")
	}
	requireCatalogRequest(t, requests, "0", "1")

	// 2. 标签修改保留运势记录并重新取图；刷新本人只影响当前会话。
	harness.Text(chat, member, "/运势偏好 标签 猫耳、白发")
	requirePictures(t, harness.Text(chat, member, "jrys"), 1, false)
	takeFortuneRender(t, renders)
	requireCatalogRequest(t, requests, "0", "1", "猫耳", "白发")
	harness.Text(chat, member, "/刷新运势").RequireReply(t, "Cleared 1 daily fortunes. View again to draw a new result.")
	requirePictures(t, harness.Text(chat, member, "jrys"), 1, false)
	takeFortuneRender(t, renders)
	requireCatalogRequest(t, requests, "0", "1", "猫耳", "白发")

	// 3. 渲染失败保留已落库的结果与完整错误，恢复服务后复用同一结果。
	failed.Store(true)
	failure := harness.Text(chat, member, "jrys")
	broken := takeFortuneRender(t, renders)
	if len(failure.Sends) != 1 || !strings.Contains(failure.Sends[0].Text(), "fixture renderer unavailable") {
		t.Fatalf("renderer error was lost: %+v", failure)
	}
	failed.Store(false)
	requirePictures(t, harness.Text(chat, member, "jrys"), 1, false)
	restored := takeFortuneRender(t, renders)
	if broken.HTML != restored.HTML {
		t.Fatal("renderer failure changed the daily result")
	}
	select {
	case query := <-requests:
		t.Fatalf("renderer recovery fetched another image: %v", query)
	default:
	}
}

// TestFortunePermissions 通过真实 Core 检查普通用户、群管理员和全局管理员的刷新范围。
func TestFortunePermissions(t *testing.T) {
	requests := make(chan url.Values, 16)
	renders := make(chan renderedFortune, 16)
	var failed atomic.Bool
	plugin := fortuneFixture(t, requests)
	renderer := fortuneRendererFixture(t, renders, &failed)
	moderator := permission.Platform("plugintest.moderator").Implies(permission.ChatAdmin)
	harness := plugintest.New(t).Plugin(plugin).Config(plugin, `{"fortune_theme":"minimal"}`).Adapter(plugintest.AdapterID, moderator).Admin("owner").Start()
	manage(t, harness, "PUT", "/api/v2/core/render", `{"endpoint":"`+renderer.URL+`"}`, nil)
	member := plugintest.User{ID: "alice"}
	group := plugintest.Group("daily-group")
	requirePictures(t, harness.Text(group, member, "jrys"), 1, false)
	takeFortuneRender(t, renders)
	requireCatalogRequest(t, requests, "0", "1")
	denied := harness.Text(group, member, "/刷新运势")
	if len(denied.Sends) != 1 || denied.Sends[0].Text() != "An administrator is required to refresh this fortune." {
		t.Fatalf("ordinary refresh was not rejected: %+v", denied)
	}
	requirePictures(t, harness.Text(group, member, "jrys"), 1, false)
	takeFortuneRender(t, renders)
	select {
	case query := <-requests:
		t.Fatalf("denied refresh removed the daily image: %v", query)
	default:
	}
	admin := plugintest.User{ID: "moderator", Permissions: []permission.Permission{moderator.Permission()}}
	harness.Text(group, admin, "/刷新本群运势").RequireReply(t, "Cleared 1 daily fortunes. View again to draw a new result.")
	requirePictures(t, harness.Text(group, member, "jrys"), 1, false)
	takeFortuneRender(t, renders)
	requireCatalogRequest(t, requests, "0", "1")
	coreAdmin := plugintest.User{ID: "owner"}
	harness.Text(group, coreAdmin, "/刷新全局运势").RequireReply(t, "Cleared 1 daily fortunes. View again to draw a new result.")
}

// TestFortuneProfile 验证运势独立分级、会话允许范围和收紧配置后的缓存保护。
func TestFortuneProfile(t *testing.T) {
	requests := make(chan url.Values, 16)
	renders := make(chan renderedFortune, 16)
	var failed atomic.Bool
	plugin := fortuneFixture(t, requests)
	renderer := fortuneRendererFixture(t, renders, &failed)
	harness := plugintest.New(t).Plugin(plugin).Config(plugin, `{"fortune_theme":"minimal"}`).Start()
	manage(t, harness, "PUT", "/api/v2/core/render", `{"endpoint":"`+renderer.URL+`"}`, nil)
	var profile struct{ ID string }
	manage(t, harness, "POST", "/api/v2/profiles", `{"name":"Adult fortune","color":"teal"}`, &profile)
	manage(t, harness, "PATCH", "/api/v2/profiles/"+profile.ID+"/plugins/alonabot-plugin-setu", `{"overrides":{"content_mode":"mix","fortune_content_mode":"r18"}}`, nil)
	manage(t, harness, "PUT", "/api/v2/profiles/assignments/sessions", `{"session":"test:group:adult-fortune","profile":"`+profile.ID+`"}`, nil)
	member := plugintest.User{ID: "alice"}
	adult := plugintest.Group("adult-fortune")
	requirePictures(t, harness.Text(adult, member, "jrys"), 1, false)
	takeFortuneRender(t, renders)
	requireCatalogRequest(t, requests, "1", "1")
	safe := plugintest.Private(member.ID)
	requirePictures(t, harness.Text(safe, member, "jrys"), 1, false)
	takeFortuneRender(t, renders)
	requireCatalogRequest(t, requests, "0", "1")
	manage(t, harness, "PATCH", "/api/v2/profiles/"+profile.ID+"/plugins/alonabot-plugin-setu", `{"overrides":{"content_mode":"mix","fortune_content_mode":"sfw"}}`, nil)
	denied := harness.Text(adult, member, "jrys")
	if len(denied.Sends) != 1 || !strings.Contains(denied.Sends[0].Text(), "saved fortune contains R18") {
		t.Fatalf("tightened fortune policy served saved adult content: %+v", denied)
	}
	select {
	case request := <-renders:
		t.Fatalf("blocked adult fortune was rendered: %s", request.HTML)
	default:
	}
	// 修改标签后按当前 SFW 设置重新取图，并保持当日星级。
	harness.Text(adult, member, "/运势偏好 标签 白发")
	requirePictures(t, harness.Text(adult, member, "jrys"), 1, false)
	takeFortuneRender(t, renders)
	requireCatalogRequest(t, requests, "0", "1", "白发")
}

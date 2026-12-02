//go:build integration

package cdn

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golemwx/frame/adapters/http/httpclient"
	hostcdn "github.com/golemwx/frame/internal/host/cdn"
	sdkframe "github.com/golemwx/sdk/frame"
	"github.com/golemwx/sdk/topic"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
)

// downloadFixtureState 模拟已完成登录与缓存准备的 Frame
type downloadFixtureState struct{}

// Account 返回测试运行账号
func (downloadFixtureState) Account() (*contacttype.Contact, error) {
	return &contacttype.Contact{Username: "self"}, nil
}

// Ready 返回固定的业务就绪状态
func (downloadFixtureState) Ready() bool { return true }

// TestPluginDownloadRPC 验证 SDK 插件经过宿主、HTTP adapter 和人工 Core 读取四种资源
func TestPluginDownloadRPC(t *testing.T) {
	// 假 Core 与插件共用合成密钥，不需要真实 CDN 参数
	fixtureKey := strings.Repeat("01", 16)
	id := fmt.Sprintf("cdn-download-%d", time.Now().UnixNano())
	binary := filepath.Join(t.TempDir(), "download-plugin.exe")
	buildCtx, stopBuild := context.WithTimeout(t.Context(), time.Minute)
	defer stopBuild()
	build := exec.CommandContext(buildCtx, "go", "build", "-mod=readonly", "-ldflags", "-X main.fixtureID="+id, "-o", binary, "./testdata/downloadplugin")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("构建 CDN 测试插件失败: %v\n%s", err, output)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mediaType, size := "", "20"
		switch r.URL.Path {
		case "/api/cdn/download/image":
			mediaType, size = "image", ""
		case "/api/cdn/download/video":
			mediaType = "video"
		case "/api/cdn/download/video_cover":
			mediaType = "video_cover"
		case "/api/cdn/download/file":
			mediaType = "file"
		default:
			t.Errorf("未预期的下载路由: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		query := r.URL.Query()
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer fixture" ||
			query.Get("key") != fixtureKey || query.Get("size") != size || (size == "" && query.Has("size")) {
			t.Errorf("下载请求的方法、鉴权、密钥或 size 不符: %s", mediaType)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch query.Get("id") {
		case "empty":
			w.WriteHeader(http.StatusOK)
		case "expired":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"code":-21,"message":"资源已过期"}`)
		case mediaType:
			w.Header().Set("Content-Disposition", "attachment")
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = io.WriteString(w, "media:"+mediaType)
		default:
			t.Errorf("下载请求的媒体引用不符: %s", mediaType)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	httpClient, err := httpclient.New(httpclient.Options{BaseURL: server.URL, Token: "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	service, err := hostcdn.New(hostcdn.Dependencies{Core: New(httpClient), State: downloadFixtureState{}, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	services, err := sdkframe.NewServices(service)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	plugin, err := sdkframe.Open(ctx, binary, services, sdkframe.Callbacks{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = plugin.Close() }()
	for _, step := range []func(context.Context) error{plugin.Initialize, plugin.Load, plugin.Enable} {
		if err := step(ctx); err != nil {
			t.Fatal(err)
		}
	}

	for _, mediaType := range []string{"image", "video", "video_cover", "file"} {
		for _, fileID := range []string{mediaType, "empty", "expired"} {
			t.Run(mediaType+"/"+fileID, func(t *testing.T) {
				event := &eventtype.Event{Topic: topic.MessageImage, Data: &eventtype.Event_Message{Message: &messagetype.Message{
					Content: mediaType, Sender: &contacttype.Contact{Username: "alice"}, Direction: messagetype.DirectionInbound,
					Data: &messagetype.Message_Image{Image: &messagetype.Image{Media: &messagetype.Media{
						FileID: fileID, AesKey: fixtureKey, Size: 20,
					}}},
				}}}
				if handled, err := plugin.Consume(ctx, event); err != nil || !handled {
					t.Fatalf("插件未读取预期正文或错误: handled=%v err=%v", handled, err)
				}
			})
		}
	}
}

package main

import (
	"context"
	"io"
	"log/slog"
	"os"

	"github.com/golemwx/sdk/business/cdn"
	"github.com/golemwx/sdk/plugin"
	"github.com/golemwx/sdk/topic"
	cdntype "github.com/golemwx/sdk/types/cdn"
	eventtype "github.com/golemwx/sdk/types/event"
	plugintype "github.com/golemwx/sdk/types/plugin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// fixtureID 在测试构建时注入，避免并行测试的插件锁冲突
var fixtureID = "cdn-download-fixture"

// downloadPlugin 通过 SDK 反向调用真实 CDN 下载能力
type downloadPlugin struct {
	CDN cdn.Ability // 注入的 SDK CDN 能力
}

// Metadata 返回测试插件的标识
func (*downloadPlugin) Metadata() *plugintype.Metadata {
	return &plugintype.Metadata{ID: fixtureID}
}

// Subscriptions 使用图片事件传入待测试的媒体引用与下载方法
func (*downloadPlugin) Subscriptions() []*plugintype.Subscription {
	return []*plugintype.Subscription{{Topic: topic.MessageImage, Mode: plugintype.SubscribeModeConsumer}}
}

// OnConsume 读完整个 SDK 流，核实正文或读取器返回的状态
func (p *downloadPlugin) OnConsume(ctx context.Context, event *eventtype.Event) bool {
	message := event.GetMessage()
	metadata := &cdntype.DownloadMetadata{Media: message.GetImage().GetMedia()}
	var reader io.ReadCloser
	var err error
	switch message.GetContent() {
	case "image":
		reader, err = p.CDN.DownloadImage(ctx, metadata)
	case "video":
		reader, err = p.CDN.DownloadVideo(ctx, metadata)
	case "video_cover":
		reader, err = p.CDN.DownloadVideoCover(ctx, metadata)
	case "file":
		reader, err = p.CDN.DownloadFile(ctx, metadata)
	default:
		return false
	}
	if err != nil || reader == nil {
		return false
	}
	defer func() { _ = reader.Close() }()
	body, err := io.ReadAll(reader)
	switch metadata.GetMedia().GetFileID() {
	case "empty":
		return len(body) == 0 && status.Code(err) == codes.Internal
	case "expired":
		return len(body) == 0 && status.Code(err) == codes.Unknown
	default:
		return err == nil && string(body) == "media:"+message.GetContent()
	}
}

// main 启动真实的 SDK 插件进程
func main() {
	if err := plugin.Serve(&downloadPlugin{}); err != nil {
		slog.Error("启动 CDN 测试插件失败", "error", err)
		os.Exit(1)
	}
}

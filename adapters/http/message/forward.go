package message

import (
	"context"
	"github.com/golemwx/frame/internal/coreport"
)

// ForwardXMLImage 原样提交图片 XML，不重新上传
func (c *Client) ForwardXMLImage(ctx context.Context, receiver, xml string) (coreport.SendResult, error) {
	return c.sendJSON(ctx, "/api/message/forward/xml/image", forwardRequest{receiver, xml}, responseImage)
}

// ForwardXMLVideo 原样提交视频 XML，不重新上传
func (c *Client) ForwardXMLVideo(ctx context.Context, receiver, xml string) (coreport.SendResult, error) {
	return c.sendJSON(ctx, "/api/message/forward/xml/video", forwardRequest{receiver, xml}, responseVideo)
}

// ForwardXMLFile 原样提交附件 XML，不重新上传
func (c *Client) ForwardXMLFile(ctx context.Context, receiver, xml string) (coreport.SendResult, error) {
	return c.sendJSON(ctx, "/api/message/forward/xml/file", forwardRequest{receiver, xml}, responseApp)
}

// ForwardCDNImage 提交已有图片和缩略图资源
func (c *Client) ForwardCDNImage(ctx context.Context, receiver string, params coreport.ImageInfo) (coreport.SendResult, error) {
	body := struct {
		Receiver  string `json:"receiver"` // 接收者
		imageInfo        // 已有图片资源
	}{receiver, imageInfo(params)}
	return c.sendJSON(ctx, "/api/message/forward/cdn/image", body, responseImage)
}

// ForwardCDNVideo 提交已有视频和封面，保留可选加密版本
func (c *Client) ForwardCDNVideo(ctx context.Context, receiver string, params coreport.VideoInfo) (coreport.SendResult, error) {
	body := struct {
		Receiver  string `json:"receiver"` // 接收者
		videoInfo        // 已有视频资源
	}{receiver, videoInfo(params)}
	return c.sendJSON(ctx, "/api/message/forward/cdn/video", body, responseVideo)
}

// ForwardCDNFile 提交已有附件资源，大文件业务交给 Core
func (c *Client) ForwardCDNFile(ctx context.Context, receiver string, params coreport.FileInfo) (coreport.SendResult, error) {
	body := struct {
		Receiver string `json:"receiver"` // 接收者
		fileInfo        // 已有附件资源
	}{receiver, fileInfo(params)}
	return c.sendJSON(ctx, "/api/message/forward/cdn/file", body, responseApp)
}

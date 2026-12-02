package cdn

import (
	"context"
	"net/http"
	"net/url"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// Client 通过 Core HTTP 接口上传和下载媒体
type Client struct {
	client *httpclient.Client // 共享传输客户端
}

var _ coreport.CDN = (*Client)(nil)

// New 创建使用共享传输客户端的媒体适配器
func New(client *httpclient.Client) *Client { return &Client{client: client} }

// UploadImage 上传聊天或记录图片，不发送消息
func (c *Client) UploadImage(ctx context.Context, source coreport.UploadSource, purpose coreport.UploadPurpose) (coreport.MediaResult, error) {
	fields := url.Values{"purpose": {string(purpose)}}
	var data coreport.CDNImageData
	if err := c.upload(ctx, "/api/cdn/upload/image", source, fields, &data); err != nil {
		return coreport.MediaResult{}, err
	}
	return fromImage(&data, purpose), nil
}

// UploadVideo 上传聊天或记录视频及独立封面
func (c *Client) UploadVideo(ctx context.Context, source coreport.VideoSource, purpose coreport.UploadPurpose) (coreport.MediaResult, error) {
	var data coreport.CDNVideoData
	if err := c.uploadVideo(ctx, "/api/cdn/upload/video", source, url.Values{"purpose": {string(purpose)}}, &data); err != nil {
		return coreport.MediaResult{}, err
	}
	return fromVideo(&data), nil
}

// UploadFile 上传普通文件
func (c *Client) UploadFile(ctx context.Context, source coreport.UploadSource) (coreport.MediaResult, error) {
	var data coreport.UploadFileData
	if err := c.upload(ctx, "/api/cdn/upload/file", source, url.Values{"name": {source.Name}}, &data); err != nil {
		return coreport.MediaResult{}, err
	}
	return fromFile(&data), nil
}

// UploadMomentsImage 上传朋友圈图片
func (c *Client) UploadMomentsImage(ctx context.Context, source coreport.UploadSource) (coreport.MediaResult, error) {
	var data coreport.UploadMomentsImageData
	if err := c.upload(ctx, "/api/cdn/upload/moments/image", source, nil, &data); err != nil {
		return coreport.MediaResult{}, err
	}
	return fromMomentsImage(&data), nil
}

// UploadMomentsVideo 上传朋友圈视频及可选封面
func (c *Client) UploadMomentsVideo(ctx context.Context, source coreport.VideoSource) (coreport.MediaResult, error) {
	var data coreport.UploadMomentsVideoData
	if err := c.uploadVideo(ctx, "/api/cdn/upload/moments/video", source, nil, &data); err != nil {
		return coreport.MediaResult{}, err
	}
	return fromMomentsVideo(&data), nil
}

// upload 构造单文件上传表单，来源由调用方持有
func (c *Client) upload(ctx context.Context, path string, source coreport.UploadSource, fields url.Values, result any) error {
	if fields == nil {
		fields = make(url.Values)
	}
	var parts []httpclient.Part
	if err := appendSource(path, source, "file", "url", fields, &parts); err != nil {
		return err
	}
	return c.client.Upload(ctx, http.MethodPost, path, fields, parts, result)
}

// uploadVideo 独立选择视频和封面的上传来源
func (c *Client) uploadVideo(ctx context.Context, path string, source coreport.VideoSource, fields url.Values, result any) error {
	if fields == nil {
		fields = make(url.Values)
	}
	var parts []httpclient.Part
	if err := appendSource(path, source.Video, "video_file", "video_url", fields, &parts); err != nil {
		return err
	}
	if source.Thumb != nil {
		if err := appendSource(path, *source.Thumb, "thumb_file", "thumb_url", fields, &parts); err != nil {
			return err
		}
	}
	return c.client.Upload(ctx, http.MethodPost, path, fields, parts, result)
}

// appendSource 优先借用 Reader，没有 Reader 时原样传递 URL
func appendSource(path string, source coreport.UploadSource, fileField, urlField string, fields url.Values, parts *[]httpclient.Part) error {
	if source.Reader != nil {
		*parts = append(*parts, httpclient.Part{Field: fileField, Name: source.Name, Reader: source.Reader})
		return nil
	}
	if source.URL != "" {
		fields.Set(urlField, source.URL)
		return nil
	}
	return &coreport.Error{Operation: http.MethodPost + " " + path, Kind: coreport.ErrorInvalidArgument, Message: "上传来源缺少 Reader 或 URL: " + fileField}
}

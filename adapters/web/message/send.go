package message

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/golemwx/frame/adapters/web/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// Client 通过 Core HTTP 接口发送和转发消息
type Client struct {
	client *httpclient.Client // 共享传输客户端
}

var _ coreport.Message = (*Client)(nil)

// New 创建使用共享传输客户端的消息适配器
func New(client *httpclient.Client) *Client { return &Client{client: client} }

// SendText 原样发送正文和提醒用户
func (c *Client) SendText(ctx context.Context, receiver, content, remind string) (coreport.SendResult, error) {
	return c.sendJSON(ctx, "/api/message/text", textRequest{receiver, content, remind}, responseText)
}

// SendPat 向指定会话中的用户发送拍一拍
func (c *Client) SendPat(ctx context.Context, receiver, pattedUsername string) (coreport.SendResult, error) {
	return c.sendJSON(ctx, "/api/message/pat", patRequest{receiver, pattedUsername}, responsePat)
}

// SendQuote 引用已有消息回复文本
func (c *Client) SendQuote(ctx context.Context, receiver, content string, refer coreport.QuoteReference) (coreport.SendResult, error) {
	body := quoteRequest{
		Receiver: receiver,
		Content:  content,
		Refer: quoteReference{
			Type:        refer.Type,
			NewID:       refer.NewID,
			FromUser:    refer.FromUser,
			ChatUser:    refer.ChatUser,
			DisplayName: refer.DisplayName,
			Content:     refer.Content,
			Source:      refer.Source,
			CreateTime:  refer.CreateTime,
		},
	}
	return c.sendJSON(ctx, "/api/message/quote", body, responseApp)
}

// SendApp 发送调用方提供的完整应用 XML
func (c *Client) SendApp(ctx context.Context, receiver, xml string, kind int32) (coreport.SendResult, error) {
	return c.sendJSON(ctx, "/api/message/app", appRequest{receiver, xml, kind}, responseApp)
}

// SendRecord 发送结构化记录，仅传已有资源引用
func (c *Client) SendRecord(ctx context.Context, receiver string, params coreport.Record) (coreport.SendResult, error) {
	body := recordRequest{receiver, params.Title, params.Description, params.FromScene, params.IsChatRoom, recordItems(params.Items)}
	return c.sendJSON(ctx, "/api/message/record", body, responseApp)
}

// SendNote 发送结构化笔记和可选的已有主文档
func (c *Client) SendNote(ctx context.Context, receiver string, params coreport.Note) (coreport.SendResult, error) {
	body := noteRequest{receiver, params.Title, params.Description, params.Author, params.Editor, params.EditTime, recordItems(params.Items), (*recordMedia)(params.HTML)}
	return c.sendJSON(ctx, "/api/message/note", body, responseApp)
}

// SendLink 发送链接卡片
func (c *Client) SendLink(ctx context.Context, receiver, title, description, url, thumbURL string) (coreport.SendResult, error) {
	return c.sendJSON(ctx, "/api/message/link", linkRequest{receiver, title, description, url, thumbURL}, responseApp)
}

// SendMusic 将 Frame 音乐字段映射为 Core 的新请求结构，不下载音频
func (c *Client) SendMusic(ctx context.Context, receiver string, params coreport.Music) (coreport.SendResult, error) {
	body := musicRequest{
		Receiver: receiver,
		Song:     params.Title,
		Singer:   params.Description,
		Link:     params.URL,
		URL:      params.DataURL,
		Cover:    params.AlbumURL,
		Lyric:    params.Lyric,
		MID:      params.MID,
		App: musicAppInfo{
			ID:      params.AppID,
			Name:    params.AppName,
			Version: params.AppVersion,
		},
	}
	return c.sendJSON(ctx, "/api/message/music", body, responseApp)
}

// SendPosition 发送位置卡片，经纬度不交换
func (c *Client) SendPosition(ctx context.Context, receiver, label, name string, longitude, latitude, scale float64) (coreport.SendResult, error) {
	return c.sendJSON(ctx, "/api/message/position", positionRequest{receiver, label, name, longitude, latitude, scale}, responseText)
}

// SendNameCard 发送联系人名片
func (c *Client) SendNameCard(ctx context.Context, receiver, username, nickname, alias string) (coreport.SendResult, error) {
	return c.sendJSON(ctx, "/api/message/namecard", nameCardRequest{receiver, username, nickname, alias}, responseText)
}

// SendEmoji 发送已有 MD5 或上传表情，允许仅 MD5 来源
func (c *Client) SendEmoji(ctx context.Context, receiver, md5 string, source coreport.UploadSource, referID uint64) (coreport.SendResult, error) {
	fields := url.Values{"receiver": {receiver}, "md5": {md5}, "refer_id": {strconv.FormatUint(referID, 10)}}
	var parts []httpclient.Part
	if source.Reader != nil || source.URL != "" || md5 == "" {
		if err := appendSource("/api/message/emoji", source, "file", "url", fields, &parts); err != nil {
			return coreport.SendResult{}, err
		}
	}
	return c.sendUpload(ctx, "/api/message/emoji", fields, parts, responseEmoji)
}

// SendImage 上传并发送图片，引用标识使用精确十进制
func (c *Client) SendImage(ctx context.Context, receiver string, source coreport.UploadSource, referID uint64) (coreport.SendResult, error) {
	fields := url.Values{"receiver": {receiver}, "refer_id": {strconv.FormatUint(referID, 10)}}
	return c.sendSource(ctx, "/api/message/image", source, fields, responseImage)
}

// SendVoice 上传并发送语音，duration 保持毫秒
func (c *Client) SendVoice(ctx context.Context, receiver string, source coreport.UploadSource, duration, format int32) (coreport.SendResult, error) {
	fields := url.Values{"receiver": {receiver}, "duration": {strconv.FormatInt(int64(duration), 10)}, "format": {strconv.FormatInt(int64(format), 10)}}
	return c.sendSource(ctx, "/api/message/voice", source, fields, responseVoice)
}

// SendVideo 独立上传视频和可选封面，duration 保持秒
func (c *Client) SendVideo(ctx context.Context, receiver string, source coreport.VideoSource, duration uint32, referID uint64) (coreport.SendResult, error) {
	const path = "/api/message/video" // 视频发送路径
	fields := url.Values{"receiver": {receiver}, "duration": {strconv.FormatUint(uint64(duration), 10)}, "refer_id": {strconv.FormatUint(referID, 10)}}
	var parts []httpclient.Part
	if err := appendSource(path, source.Video, "video_file", "video_url", fields, &parts); err != nil {
		return coreport.SendResult{}, err
	}
	if source.Thumb != nil {
		if err := appendSource(path, *source.Thumb, "thumb_file", "thumb_url", fields, &parts); err != nil {
			return coreport.SendResult{}, err
		}
	}
	return c.sendUpload(ctx, path, fields, parts, responseVideo)
}

// SendFile 上传并发送文件，显式文件名交给 Core 处理
func (c *Client) SendFile(ctx context.Context, receiver string, source coreport.UploadSource) (coreport.SendResult, error) {
	fields := url.Values{"receiver": {receiver}, "name": {source.Name}}
	return c.sendSource(ctx, "/api/message/file", source, fields, responseApp)
}

// sendJSON 执行一次 JSON 发送操作，不重试
func (c *Client) sendJSON(ctx context.Context, path string, body any, kind responseKind) (coreport.SendResult, error) {
	return decodeSend(path, kind, func(target any) error { return c.client.DoJSON(ctx, http.MethodPost, path, nil, body, target) })
}

// sendSource 选择单个媒体来源并执行上传
func (c *Client) sendSource(ctx context.Context, path string, source coreport.UploadSource, fields url.Values, kind responseKind) (coreport.SendResult, error) {
	var parts []httpclient.Part
	if err := appendSource(path, source, "file", "url", fields, &parts); err != nil {
		return coreport.SendResult{}, err
	}
	return c.sendUpload(ctx, path, fields, parts, kind)
}

// sendUpload 执行一次 multipart 发送操作，不重试
func (c *Client) sendUpload(ctx context.Context, path string, fields url.Values, parts []httpclient.Part, kind responseKind) (coreport.SendResult, error) {
	return decodeSend(path, kind, func(target any) error { return c.client.Upload(ctx, http.MethodPost, path, fields, parts, target) })
}

// appendSource 优先借用 Reader，否则把原始 URL 交给 Core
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

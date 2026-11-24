package miniapp

import (
	"context"
	"net/http"
	"net/url"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// GetRandomAvatar 通过查询参数获取随机头像
func (c *Client) GetRandomAvatar(ctx context.Context, appID string) (coreport.MiniappOAuthGetRandomAvatarResult, error) {
	var raw coreport.MiniappOAuthGetRandomAvatarResult
	err := c.getApp(ctx, "avatar/random", appID, &raw)
	return raw, responseError("GetRandomAvatar", err, raw.BaseResponse, nil)
}

// AddAvatar 设置头像和昵称，成功不要求 data
func (c *Client) AddAvatar(ctx context.Context, appID, nickname, fileKey string) error {
	return c.post(ctx, "avatar", avatarRequest{AppID: appID, Nickname: nickname, FileKey: fileKey}, nil, appID, nickname, fileKey)
}

// UploadAvatarImg 支持借用文件或保留原有图片地址
func (c *Client) UploadAvatarImg(ctx context.Context, appID string, source coreport.UploadSource) (coreport.MiniappOAuthAddAvatarImageResult, error) {
	var raw coreport.MiniappOAuthAddAvatarImageResult
	if err := validate("avatar/upload", appID); err != nil {
		return raw, err
	}
	if source.Reader == nil && source.URL == "" {
		return raw, &coreport.Error{Operation: "UploadAvatarImg", Kind: coreport.ErrorInvalidArgument, Message: "头像来源不能为空"}
	}
	if source.Reader == nil {
		err := c.post(ctx, "avatar/upload", uploadAvatarRequest{AppID: appID, ImageURL: source.URL}, &raw, appID, source.URL)
		return raw, responseError("UploadAvatarImg", err, raw.BaseResponse, nil)
	}
	name := source.Name
	if name == "" {
		name = "avatar"
	}
	fields := make(url.Values)
	fields.Set("app_id", appID)
	files := []httpclient.Part{{Field: "file", Name: name, Reader: source.Reader}}
	err := c.client.Upload(ctx, http.MethodPost, "/api/miniapp/avatar/upload", fields, files, &raw)
	return raw, responseError("UploadAvatarImg", err, raw.BaseResponse, nil)
}

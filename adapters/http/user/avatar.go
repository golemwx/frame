package user

import (
	"context"
	"net/http"
	"net/url"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// UploadAvatar 按来源优先级上传头像，返回后不关闭借用的 Reader
func (c *Client) UploadAvatar(ctx context.Context, source coreport.UploadSource) (coreport.UserUploadAvatarResult, error) {
	var result coreport.UserUploadAvatarResult
	if source.Reader == nil && source.URL == "" {
		return result, &coreport.Error{Operation: "user.UploadAvatar", Kind: coreport.ErrorInvalidArgument, Message: "头像来源不能为空"}
	}
	fields := make(url.Values)
	var files []httpclient.Part
	if source.Reader != nil {
		name := source.Name
		if name == "" {
			name = "avatar"
		}
		files = []httpclient.Part{{Field: "file", Name: name, Reader: source.Reader}}
	} else {
		fields.Set("url", source.URL)
	}
	if err := c.client.Upload(ctx, http.MethodPost, "/api/user/avatar", fields, files, &result); err != nil {
		return result, err
	}
	return result, checkBase("user.UploadAvatar", result.BaseResponse)
}

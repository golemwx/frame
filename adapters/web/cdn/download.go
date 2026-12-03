package cdn

import (
	"context"
	"io"
	"net/url"
	"strconv"

	"github.com/golemwx/frame/internal/coreport"
)

// DownloadTo 按资源类型流式下载到借用的目标，不关闭目标
func (c *Client) DownloadTo(ctx context.Context, params coreport.DownloadParams, target io.Writer) error {
	var path string
	switch params.Type {
	case coreport.MediaImage:
		path = "/api/cdn/download/image"
	case coreport.MediaVideo:
		path = "/api/cdn/download/video"
	case coreport.MediaVideoCover:
		path = "/api/cdn/download/video_cover"
	case coreport.MediaFile:
		path = "/api/cdn/download/file"
	default:
		return &coreport.Error{Operation: "CDN DownloadTo", Kind: coreport.ErrorInvalidArgument, Message: "未知的下载资源类型"}
	}
	query := url.Values{"id": {params.FileID}, "key": {params.AESKey}}
	if params.Size != 0 {
		query.Set("size", strconv.FormatUint(params.Size, 10))
	}
	if params.Name != "" {
		query.Set("name", params.Name)
	}
	return c.client.DownloadTo(ctx, path, query, target)
}

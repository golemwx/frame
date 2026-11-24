package moments

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// Post 以 multipart 流式发布媒体，并关闭本次调用独占的流
func (c *Client) Post(ctx context.Context, params coreport.MomentsPostParams) (coreport.MomentsPostResult, error) {
	imageCount := len(params.Images)
	for _, imageURL := range strings.Split(params.ImagesURL, ",") {
		if strings.TrimSpace(imageURL) != "" {
			imageCount++
		}
	}
	if imageCount > 9 || (imageCount > 0 && (params.Video != nil || params.VideoURL != "")) {
		return coreport.MomentsPostResult{}, invalid("Post", "图片不能超过九张且不能与视频混用")
	}
	fields := url.Values{
		"content": {params.Content}, "client_id": {params.ClientID},
		"privacy":    {strconv.FormatUint(uint64(params.Privacy), 10)},
		"with_users": params.WithUsers, "visible_users": params.VisibleUsers,
		"blacklist": params.Blacklist, "app_name": {params.AppName}, "app_id": {params.AppID},
		"images_url": {params.ImagesURL}, "video_url": {params.VideoURL}, "cover_url": {params.CoverURL},
	}
	var readers []io.ReadCloser
	defer func() {
		for _, reader := range readers {
			_ = reader.Close()
		}
	}()

	files := make([]httpclient.Part, 0, len(params.Images)+2)
	// 本地来源只在参数检查通过后打开，上传器只借用本次调用拥有的流
	appendFile := func(field, name string, file coreport.MomentsPostFile) error {
		if err := ctx.Err(); err != nil {
			kind, message := coreport.ErrorCanceled, "发布已取消"
			if errors.Is(err, context.DeadlineExceeded) {
				kind, message = coreport.ErrorDeadline, "发布已超时"
			}

			return &coreport.Error{Operation: "moments.Post", Kind: kind, Message: message, Cause: err}
		}
		if file.Open == nil || file.Size < 0 {
			return invalid("Post", "媒体打开函数或文件大小无效")
		}
		reader, err := file.Open()
		if reader != nil {
			readers = append(readers, reader)
		}
		if err != nil {
			return &coreport.Error{Operation: "moments.Post", Kind: coreport.ErrorTransport, Message: "打开朋友圈媒体失败", Cause: err}
		}
		if reader == nil {
			return invalid("Post", "媒体打开函数返回空流")
		}
		files = append(files, httpclient.Part{Field: field, Name: name, Reader: reader})
		return nil
	}
	for i, image := range params.Images {
		if err := appendFile("images", fmt.Sprintf("image-%d", i+1), image); err != nil {
			return coreport.MomentsPostResult{}, err
		}
	}
	if params.Video != nil {
		if err := appendFile("video", "video", *params.Video); err != nil {
			return coreport.MomentsPostResult{}, err
		}
	}
	if params.Cover != nil {
		if err := appendFile("cover", "cover", *params.Cover); err != nil {
			return coreport.MomentsPostResult{}, err
		}
	}
	var raw coreport.MomentsPostResult
	err := c.client.Upload(ctx, http.MethodPost, "/api/moments", fields, files, &raw)
	return raw, responseError("Post", err, raw.BaseResponse)
}

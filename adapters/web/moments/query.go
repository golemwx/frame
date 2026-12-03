package moments

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"strconv"

	"github.com/golemwx/frame/internal/coreport"
)

// Timeline 以精确十进制和 Base64 查询时间线
func (c *Client) Timeline(ctx context.Context, params coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
	query := url.Values{
		"first_page_md5":      {params.FirstPageMD5},
		"max_id":              {strconv.FormatUint(params.MaxID, 10)},
		"min_filter_id":       {strconv.FormatUint(params.MinFilterID, 10)},
		"last_request_time":   {strconv.FormatUint(uint64(params.LastRequestTime), 10)},
		"client_latest_id":    {strconv.FormatUint(params.ClientLatestID, 10)},
		"update_scene":        {strconv.FormatUint(uint64(params.UpdateScene), 10)},
		"pull_type":           {strconv.FormatUint(uint64(params.PullType), 10)},
		"min_id_for_pre_page": {strconv.FormatUint(params.MinIDForPrePage, 10)},
		"min_id_for_unread":   {strconv.FormatUint(params.MinIDForUnread, 10)},
	}
	if len(params.Session) != 0 {
		query.Set("session", base64.StdEncoding.EncodeToString(params.Session))
	}
	var raw coreport.MomentsTimelineResult
	err := c.client.DoJSON(ctx, http.MethodGet, "/api/moments/timeline", query, nil, &raw)
	return raw, responseError("Timeline", err, raw.BaseResponse)
}

// UserPage 查询用户主页，空用户名交由 Core 解释为当前用户
func (c *Client) UserPage(ctx context.Context, params coreport.MomentsUserPageParams) (coreport.MomentsUserPageResult, error) {
	query := url.Values{
		"username":          {params.Username},
		"first_page_md5":    {params.FirstPageMD5},
		"max_id":            {strconv.FormatUint(params.MaxID, 10)},
		"source":            {strconv.FormatUint(uint64(params.Source), 10)},
		"min_filter_id":     {strconv.FormatUint(params.MinFilterID, 10)},
		"last_request_time": {strconv.FormatUint(uint64(params.LastRequestTime), 10)},
		"filter_type":       {strconv.FormatUint(uint64(params.FilterType), 10)},
	}
	var raw coreport.MomentsUserPageResult
	err := c.client.DoJSON(ctx, http.MethodGet, "/api/moments/user", query, nil, &raw)
	return raw, responseError("UserPage", err, raw.BaseResponse)
}

// Detail 获取正数标识对应的朋友圈详情
func (c *Client) Detail(ctx context.Context, id uint64) (coreport.MomentsDetailResult, error) {
	if id == 0 {
		return coreport.MomentsDetailResult{}, invalid("Detail", "朋友圈标识必须大于零")
	}
	var raw coreport.MomentsDetailResult
	err := c.client.DoJSON(ctx, http.MethodGet, "/api/moments/"+strconv.FormatUint(id, 10), nil, nil, &raw)
	return raw, responseError("Detail", err, raw.BaseResponse)
}

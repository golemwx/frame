package favorite

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"strconv"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

var _ coreport.Favorite = (*Client)(nil)

// Client 接入收藏 HTTP 能力，不维护同步状态
type Client struct {
	client *httpclient.Client // 共享传输客户端
}

// New 创建收藏客户端
func New(client *httpclient.Client) *Client { return &Client{client: client} }

// GetInfo 获取收藏容量信息
func (c *Client) GetInfo(ctx context.Context) (coreport.FavoriteGetInfoResult, error) {
	var raw coreport.FavoriteGetInfoResult
	err := c.client.DoJSON(ctx, http.MethodGet, "/api/favorite/info", nil, nil, &raw)
	if err == nil {
		err = checkBase("favorite.GetInfo", raw.BaseResponse)
	}
	return raw, err
}

// BatchGetItems 按原顺序批量获取收藏详情
func (c *Client) BatchGetItems(ctx context.Context, ids []int32) (coreport.FavoriteBatchGetItemResult, error) {
	query := itemQuery(ids)
	var raw coreport.FavoriteBatchGetItemResult
	err := c.client.DoJSON(ctx, http.MethodGet, "/api/favorite/items", query, nil, &raw)
	if err == nil {
		err = checkBase("favorite.BatchGetItems", raw.BaseResponse)
	}
	return raw, err
}

// BatchDelete 提交一次批量删除并保留逐项失败
func (c *Client) BatchDelete(ctx context.Context, ids []int32) (coreport.FavoriteBatchDeleteItemResult, error) {
	query := itemQuery(ids)
	var raw coreport.FavoriteBatchDeleteItemResult
	err := c.client.DoJSON(ctx, http.MethodDelete, "/api/favorite/items", query, nil, &raw)
	if err == nil {
		err = checkBase("favorite.BatchDelete", raw.BaseResponse)
	}
	return raw, err
}

// Sync 获取一页收藏变更，首次不发送游标
func (c *Client) Sync(ctx context.Context, key []byte) (coreport.FavoriteSyncResult, error) {
	query := make(url.Values)
	if len(key) != 0 {
		query.Set("key", base64.StdEncoding.EncodeToString(key))
	}
	var raw syncResponse
	err := c.client.DoJSON(ctx, http.MethodGet, "/api/favorite/sync", query, nil, &raw)
	return coreport.FavoriteSyncResult{Items: raw.Items, Key: raw.Key, HasMore: raw.HasMore}, err
}

// Share 提交一次收藏分享，保留无符号标识和零场景
func (c *Client) Share(ctx context.Context, receiver string, ids []uint32, scene uint32) (coreport.FavoriteShareResult, error) {
	var raw coreport.FavoriteShareResult
	err := c.client.DoJSON(ctx, http.MethodPost, "/api/favorite/share", nil, shareRequest{Receiver: receiver, IDs: ids, Scene: scene}, &raw)
	if err == nil {
		err = checkBase("favorite.Share", raw.BaseResponse)
	}
	return raw, err
}

// CheckCDN 发送裸资源数组，不替调用方补造摘要
func (c *Client) CheckCDN(ctx context.Context, items []coreport.FavoriteCDNItem) (coreport.FavoriteCheckCDNResult, error) {
	body := make([]cdnItemRequest, len(items))
	for i, item := range items {
		body[i] = cdnItemRequest{ID: item.ID, MD5: item.MD5, Head256MD5: item.Head256MD5, Size: item.Size, SourceType: item.SourceType, SourceID: item.SourceID, IsThumb: item.IsThumb}
	}
	var raw coreport.FavoriteCheckCDNResult
	err := c.client.DoJSON(ctx, http.MethodPost, "/api/favorite/check", nil, body, &raw)
	if err == nil {
		err = checkBase("favorite.CheckCDN", raw.BaseResponse)
	}
	return raw, err
}

// itemQuery 以重复参数原样传递收藏标识，业务参数由 Core 校验
func itemQuery(ids []int32) url.Values {
	query := make(url.Values)
	for _, id := range ids {
		query.Add("ids", strconv.FormatInt(int64(id), 10))
	}
	return query
}

// checkBase 检查协议基础返回码，不将逐项失败变成全部成功
func checkBase(operation string, response *coreport.BaseResponseData) error {
	if response == nil || response.Code == nil || *response.Code == 0 {
		return nil
	}
	message := "Core 收藏操作失败"
	if response.Message != nil {
		message = response.Message.Value
	}
	return &coreport.Error{Operation: operation, Kind: coreport.ErrorBusiness, HTTPStatus: http.StatusOK, Code: int64(*response.Code), Message: message}
}

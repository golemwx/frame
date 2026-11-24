package contact

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/golemwx/frame/internal/coreport"
)

// List 读取 Core 已完成分页的通讯录用户名
func (c *Client) List(ctx context.Context) ([]string, error) {
	var data []string
	err := c.client.DoJSON(ctx, http.MethodGet, "/api/contact", nil, nil, &data)
	return data, err
}

// Detail 原样发送裸用户名数组并保留相互独立的资料、状态和票据
func (c *Client) Detail(ctx context.Context, usernames []string) (coreport.ContactQueryResult, error) {
	var data coreport.ContactQueryData
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/contact/detail", nil, usernames, &data); err != nil {
		return coreport.ContactQueryResult{}, err
	}
	return QueryFromData(&data), nil
}

// Search 把关键词和两个场景放入查询参数，不推断搜索场景
func (c *Client) Search(ctx context.Context, params coreport.SearchContactParams) (coreport.SearchContactResult, error) {
	query := url.Values{
		"keyword":      {params.Keyword},
		"from_scene":   {strconv.FormatUint(uint64(params.FromScene), 10)},
		"search_scene": {strconv.FormatUint(uint64(params.SearchScene), 10)},
	}
	var data coreport.SearchContactData
	if err := c.client.DoJSON(ctx, http.MethodGet, "/api/contact/search", query, nil, &data); err != nil {
		return coreport.SearchContactResult{}, err
	}
	return searchFromData(&data), nil
}

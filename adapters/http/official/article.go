package official

import (
	"context"
	"net/http"

	"github.com/golemwx/frame/internal/coreport"
)

// ReadArticle 上报文章阅读且不重试请求
func (c *Client) ReadArticle(ctx context.Context, address string) (coreport.OfficialArticleResult, error) {
	return c.article(ctx, "/api/official/article/read", address)
}

// LikeArticle 上报文章点赞且不重试请求
func (c *Client) LikeArticle(ctx context.Context, address string) (coreport.OfficialArticleResult, error) {
	return c.article(ctx, "/api/official/article/like", address)
}

// article 解码 Core 自定义文章响应，不改写响应正文
func (c *Client) article(ctx context.Context, path, address string) (coreport.OfficialArticleResult, error) {
	var wire struct {
		ResponseBody *string `json:"response_body"` // 必须存在的正文，允许空字符串
	}
	err := c.client.DoJSON(ctx, http.MethodPost, path, nil, urlRequest{URL: address}, &wire)
	if err != nil {
		return coreport.OfficialArticleResult{}, err
	}
	if wire.ResponseBody == nil {
		return coreport.OfficialArticleResult{}, &coreport.Error{Operation: http.MethodPost + " " + path, Kind: coreport.ErrorMalformedResponse, HTTPStatus: http.StatusOK, Message: "文章响应缺少 response_body"}
	}
	return coreport.OfficialArticleResult{ResponseBody: *wire.ResponseBody}, nil
}

package official

import (
	"context"

	"github.com/golemwx/frame/internal/host"
	sdkofficial "github.com/golemwx/sdk/business/official"
	officialtype "github.com/golemwx/sdk/types/official"
)

var _ sdkofficial.Ability = (*Service)(nil)

// ReadArticle 上报公众号文章阅读并保留响应正文
func (service *Service) ReadArticle(ctx context.Context, url string) (*officialtype.ArticleResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.ReadArticle(ctx, url)
	if err != nil {
		return nil, host.StatusError(err)
	}
	return &officialtype.ArticleResult{ResponseBody: result.ResponseBody}, nil
}

// LikeArticle 点赞公众号文章并保留响应正文
func (service *Service) LikeArticle(ctx context.Context, url string) (*officialtype.ArticleResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.LikeArticle(ctx, url)
	if err != nil {
		return nil, host.StatusError(err)
	}
	return &officialtype.ArticleResult{ResponseBody: result.ResponseBody}, nil
}

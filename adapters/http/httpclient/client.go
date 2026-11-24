package httpclient

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/golemwx/frame/internal/coreport"
)

// maxRedirects 是同主机重定向的最大跟随次数
const maxRedirects = 10

// Options 创建 Core HTTP 客户端所需的配置
type Options struct {
	BaseURL string       // Core HTTP 根地址，允许携带基础路径
	Token   string       // 静态 Bearer Token，空值不发送鉴权头
	Client  *http.Client // 可选的底层客户端，缺省时创建无全局超时的客户端
}

// Client 向 Core 发送 HTTP 请求并解码统一响应外壳
type Client struct {
	base       *url.URL     // 解析后的 Core 根地址
	basePath   string       // 去除结尾斜杠的已转义基础路径
	token      string       // 静态 Bearer Token
	httpClient *http.Client // 执行请求的底层客户端
}

// New 校验配置并创建 Core HTTP 客户端
func New(options Options) (*Client, error) {
	base, err := url.Parse(strings.TrimSpace(options.BaseURL))
	if err != nil {
		return nil, configError("Core 地址无法解析", err)
	}
	if base.Scheme != "http" && base.Scheme != "https" {
		return nil, configError("Core 地址只支持 http 或 https", nil)
	}
	if base.Host == "" {
		return nil, configError("Core 地址缺少主机", nil)
	}
	if base.RawQuery != "" || base.Fragment != "" || base.User != nil {
		return nil, configError("Core 地址不能携带查询参数、片段或账号信息", nil)
	}

	// 复制调用方客户端后再改写重定向策略，不影响调用方持有的实例
	httpClient := new(http.Client)
	if options.Client != nil {
		*httpClient = *options.Client
	}
	httpClient.CheckRedirect = sameHostRedirect(base, httpClient.CheckRedirect)

	return &Client{
		base:       base,
		basePath:   strings.TrimRight(base.EscapedPath(), "/"),
		token:      options.Token,
		httpClient: httpClient,
	}, nil
}

// configError 生成客户端配置错误
func configError(message string, cause error) error {
	return &coreport.Error{
		Operation: "httpclient.New",
		Kind:      coreport.ErrorInvalidArgument,
		Message:   message,
		Cause:     cause,
	}
}

// sameHostRedirect 只允许同源读取请求跳转，避免泄漏鉴权或重发写操作
func sameHostRedirect(base *url.URL, next func(*http.Request, []*http.Request) error) func(*http.Request, []*http.Request) error {
	return func(request *http.Request, via []*http.Request) error {
		if request.URL.Host != base.Host || request.URL.Scheme != base.Scheme {
			return http.ErrUseLastResponse
		}

		// 301/302/303 可能把 POST 改成 GET，必须检查原始方法而非跳转后的方法
		if len(via) > 0 && via[0].Method != http.MethodGet && via[0].Method != http.MethodHead {
			return http.ErrUseLastResponse
		}
		if len(via) >= maxRedirects {
			return fmt.Errorf("重定向超过 %d 次", maxRedirects)
		}
		if next != nil {
			return next(request, via)
		}
		return nil
	}
}

// resolve 把域传入的已转义路径和查询参数拼接到 Core 根地址
func (c *Client) resolve(path string, query url.Values) (*url.URL, error) {
	if !strings.HasPrefix(path, "/") || strings.ContainsAny(path, "?#") {
		return nil, errors.New("请求路径必须以 / 开头且不含查询参数")
	}
	for segment := range strings.SplitSeq(path, "/") {
		// 点段会被服务端或代理规整到其他路由
		if segment == "." || segment == ".." {
			return nil, errors.New("请求路径不能包含点段")
		}
	}

	escaped := c.basePath + path
	unescaped, err := url.PathUnescape(escaped)
	if err != nil {
		return nil, fmt.Errorf("请求路径转义无效: %w", err)
	}

	target := *c.base
	target.Path = unescaped
	target.RawPath = escaped
	target.RawQuery = query.Encode()

	return &target, nil
}

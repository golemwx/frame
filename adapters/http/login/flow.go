package login

import (
	"context"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// operationRun 扫码登录流在错误中的操作名
const operationRun = http.MethodGet + " " + pathLogin

// Run 执行一轮扫码登录流程，只有 Core 明确登录成功并确认账号后才返回 nil
func (c *Client) Run(ctx context.Context, sink coreport.LoginSink) error {
	if sink == nil {
		return &coreport.Error{Operation: operationRun, Kind: coreport.ErrorInvalidArgument, Message: "登录通知接收方为空"}
	}

	// 登录流没有心跳，Core 只在状态变化时写入，因此只受登录上下文约束
	response, err := c.client.OpenStream(ctx, pathLogin, nil)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()

	frames := httpclient.NewFrameReader(response.Body)

	for {
		frame, err := frames.Next()
		if err != nil {
			return httpclient.StreamError(ctx, operationRun, err)
		}
		if frame.Comment {
			continue
		}

		done, err := c.handle(ctx, sink, frame)
		if err != nil || done {
			return err
		}
	}
}

// handle 处理一个登录事件，done 为 true 表示登录已经完成
func (c *Client) handle(ctx context.Context, sink coreport.LoginSink, frame httpclient.Frame) (bool, error) {
	switch frame.Event {
	case eventQRCode:
		return false, notify(ctx, sink, qrcodeNotice(frame.Data))

	case eventStatus:
		return false, c.handleStatus(ctx, sink, frame.Data)

	case eventLogin:
		switch frame.Data {
		case loginSuccess:
			return true, c.complete(ctx, sink)
		case loginNeedVerify:
			return false, notify(ctx, sink, coreport.LoginNotice{Kind: coreport.LoginVerification})
		}

	case eventVerifyURL:
		// 人工验证地址只走独立字段，不能冒充二维码地址
		return false, notify(ctx, sink, coreport.LoginNotice{Kind: coreport.LoginVerification, VerifyURL: frame.Data})

	case eventVerifyError, eventLocalVerify:
		return false, notify(ctx, sink, coreport.LoginNotice{Kind: coreport.LoginVerification, Message: frame.Data})

	case eventError, eventLocalVerifyError:
		return false, flowError(frame.Data)
	}

	// 未识别的事件和取值不影响本轮流程
	return false, nil
}

// handleStatus 通知扫码进度，二维码过期或被取消时结束本轮
func (c *Client) handleStatus(ctx context.Context, sink coreport.LoginSink, value string) error {
	status := coreport.LoginScanStatus(value)

	switch status {
	case coreport.ScanPending, coreport.ScanScanned, coreport.ScanConfirmed,
		coreport.ScanDeviceVerify, coreport.ScanPINVerify:
		// confirmed 只是进度，登录是否完成以 login 事件为准
		return notify(ctx, sink, coreport.LoginNotice{Kind: coreport.LoginScanState, ScanStatus: status})

	case coreport.ScanTimeout:
		if err := notify(ctx, sink, coreport.LoginNotice{Kind: coreport.LoginScanState, ScanStatus: status}); err != nil {
			return err
		}
		return flowError("二维码已过期")

	case coreport.ScanCanceled:
		if err := notify(ctx, sink, coreport.LoginNotice{Kind: coreport.LoginScanState, ScanStatus: status}); err != nil {
			return err
		}
		return flowError("扫码已取消")
	}

	return nil
}

// complete 在 Core 报告登录成功后重新确认账号，再通知流程完成
func (c *Client) complete(ctx context.Context, sink coreport.LoginSink) error {
	state, err := c.Status(ctx)
	if err != nil {
		return err
	}

	// 登录成功后必须已经认证并且有账号，否则不能报告完成
	authenticated := state.Status == coreport.LoginLoggedIn ||
		state.Status == coreport.LoginOnline ||
		state.Status == coreport.LoginOffline
	if !authenticated || state.Account == nil {
		return malformed("Core 报告登录成功但状态未确认账号: "+string(state.Status), nil)
	}

	return notify(ctx, sink, coreport.LoginNotice{Kind: coreport.LoginCompleted, Account: state.Account})
}

// qrcodeNotice 构造二维码通知，只有 data URL 解码出真实图片时才携带图片字节
func qrcodeNotice(data string) coreport.LoginNotice {
	notice := coreport.LoginNotice{Kind: coreport.LoginQRCode}

	if image := decodeImageDataURL(data); image != nil {
		notice.QRCode = image
		return notice
	}

	notice.QRCodeURL = data
	return notice
}

// decodeImageDataURL 解码 Base64 图片 data URL，不是图片时返回 nil
func decodeImageDataURL(data string) []byte {
	meta, payload, found := strings.Cut(data, ",")
	if !found || !strings.HasPrefix(meta, "data:image/") || !strings.HasSuffix(meta, ";base64") {
		return nil
	}

	image, err := base64.StdEncoding.DecodeString(payload)
	if err != nil || !strings.HasPrefix(http.DetectContentType(image), "image/") {
		return nil
	}

	return image
}

// notify 把通知交给接收方，登录上下文结束时统一报告取消
func notify(ctx context.Context, sink coreport.LoginSink, notice coreport.LoginNotice) error {
	err := sink(ctx, notice)
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return httpclient.StreamError(ctx, operationRun, ctx.Err())
	}

	return err
}

// flowError 构造 Core 在登录流中报告的流程失败
func flowError(message string) error {
	return &coreport.Error{
		Operation:  operationRun,
		Kind:       coreport.ErrorBusiness,
		HTTPStatus: http.StatusOK,
		Message:    message,
	}
}

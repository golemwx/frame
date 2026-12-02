package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"io"
	"testing"

	messagebusiness "github.com/golemwx/sdk/business/message"
	capabilitytype "github.com/golemwx/sdk/types/capability"
	cdntype "github.com/golemwx/sdk/types/cdn"
	contacttype "github.com/golemwx/sdk/types/contact"
	messagetype "github.com/golemwx/sdk/types/message"
)

// TestCommandNoticeSendsRenderedImage 验证帮助文本通过渲染能力生成图片并发送到来源会话
func TestCommandNoticeSendsRenderedImage(test *testing.T) {
	imageData := testPNG(test)
	state := replyState(test)
	caller := capabilityCallerFunc(func(ctx context.Context, request *capabilitytype.Request) (*capabilitytype.Result, error) {
		if request.GetName() != "render.image.text" || request.GetFormat() != "application/json" {
			test.Fatalf("能力请求 = %+v", request)
		}
		var input struct {
			Text      string `json:"text"`
			AutoWidth bool   `json:"auto_width"`
		}
		if err := json.Unmarshal(request.GetPayload(), &input); err != nil || input.Text != "命令帮助" || !input.AutoWidth {
			test.Fatalf("渲染请求 = %+v, error = %v", input, err)
		}
		if _, ok := ctx.Deadline(); !ok {
			test.Fatal("渲染调用缺少时间预算")
		}
		return &capabilitytype.Result{Format: "image/png", Payload: imageData}, nil
	})
	uploader := &testImageUploader{upload: func(_ context.Context, metadata *cdntype.ImageUploadMetadata, source io.Reader) (*cdntype.ImageUploadResult, error) {
		actual, err := io.ReadAll(source)
		if err != nil || !bytes.Equal(actual, imageData) {
			test.Fatalf("上传图片不匹配：%v", err)
		}
		if metadata.GetPurpose() != cdntype.UploadPurposeChat || metadata.GetContentType() != "image/png" || metadata.GetSize() != int64(len(imageData)) {
			test.Fatalf("上传元数据 = %+v", metadata)
		}
		return &cdntype.ImageUploadResult{Media: &messagetype.Media{FileID: "image-id", AesKey: "image-key", Size: int64(len(imageData))}}, nil
	}}
	sender := &testMessageSender{send: func(message *messagetype.Message) error {
		if message.GetType().GetCode() != messagebusiness.TypeImage.Code || message.GetDirection() != messagetype.DirectionOutbound {
			test.Fatalf("出站图片类型或方向错误：%+v", message)
		}
		if message.GetSender().GetUsername() != "bot" || message.GetReceiver().GetUsername() != "owner" {
			test.Fatalf("图片会话地址错误：%s -> %s", message.GetSender().GetUsername(), message.GetReceiver().GetUsername())
		}
		if message.GetData().(*messagetype.Message_Image).Image.GetMedia().GetFileID() != "image-id" {
			test.Fatalf("图片媒体引用错误：%+v", message.GetData())
		}
		return nil
	}}
	service := &replyService{state: state, capabilities: caller, cdn: uploader, messages: sender}

	if err := service.CommandNotice(context.Background(), replySource(), "命令帮助"); err != nil {
		test.Fatalf("CommandNotice() error = %v", err)
	}
	if uploader.calls != 1 || len(sender.messages) != 1 {
		test.Fatalf("上传次数 = %d，发送次数 = %d", uploader.calls, len(sender.messages))
	}
}

// TestCommandNoticeFallsBackToText 验证能力缺失或返回无效图片时只回退为原提示
func TestCommandNoticeFallsBackToText(test *testing.T) {
	badPNG := &capabilitytype.Result{Format: "image/png", Payload: []byte("invalid png")}
	tests := []struct {
		name   string
		caller capabilityCaller
	}{
		{name: "能力缺失"},
		{name: "能力调用失败", caller: capabilityCallerFunc(func(context.Context, *capabilitytype.Request) (*capabilitytype.Result, error) {
			return nil, errors.New("unavailable")
		})},
		{name: "格式错误", caller: capabilityCallerFunc(func(context.Context, *capabilitytype.Request) (*capabilitytype.Result, error) {
			return &capabilitytype.Result{Format: "text/plain", Payload: []byte("not an image")}, nil
		})},
		{name: "PNG 无效", caller: capabilityCallerFunc(func(context.Context, *capabilitytype.Request) (*capabilitytype.Result, error) {
			return badPNG, nil
		})},
	}
	for _, testCase := range tests {
		test.Run(testCase.name, func(test *testing.T) {
			sender := &testMessageSender{}
			uploader := &testImageUploader{}
			service := &replyService{state: replyState(test), capabilities: testCase.caller, cdn: uploader, messages: sender}
			if err := service.CommandNotice(context.Background(), replySource(), "原始帮助"); err != nil {
				test.Fatalf("CommandNotice() error = %v", err)
			}
			if uploader.calls != 0 || len(sender.messages) != 1 {
				test.Fatalf("上传次数 = %d，发送次数 = %d", uploader.calls, len(sender.messages))
			}
			message := sender.messages[0]
			text, ok := message.GetData().(*messagetype.Message_Text)
			if !ok || text.Text.GetContent() != "原始帮助" || message.GetType().GetCode() != messagebusiness.TypeText.Code {
				test.Fatalf("文本回退消息 = %+v", message)
			}
		})
	}
}

// TestCommandNoticeDoesNotFallbackAfterSendFailure 验证上传或发图失败不会再发送文本
func TestCommandNoticeDoesNotFallbackAfterSendFailure(test *testing.T) {
	imageData := testPNG(test)
	sendErr := errors.New("send failed")
	for _, phase := range []string{"上传失败", "发送失败"} {
		test.Run(phase, func(test *testing.T) {
			caller := capabilityCallerFunc(func(context.Context, *capabilitytype.Request) (*capabilitytype.Result, error) {
				return &capabilitytype.Result{Format: "image/png", Payload: imageData}, nil
			})
			uploader := &testImageUploader{}
			if phase == "上传失败" {
				uploader.upload = func(context.Context, *cdntype.ImageUploadMetadata, io.Reader) (*cdntype.ImageUploadResult, error) {
					return nil, sendErr
				}
			} else {
				uploader.upload = func(context.Context, *cdntype.ImageUploadMetadata, io.Reader) (*cdntype.ImageUploadResult, error) {
					return &cdntype.ImageUploadResult{Media: &messagetype.Media{FileID: "id", AesKey: "key", Size: int64(len(imageData))}}, nil
				}
			}
			sender := &testMessageSender{}
			if phase == "发送失败" {
				sender.send = func(*messagetype.Message) error { return sendErr }
			}
			service := &replyService{state: replyState(test), capabilities: caller, cdn: uploader, messages: sender}

			if err := service.CommandNotice(context.Background(), replySource(), "帮助"); !errors.Is(err, sendErr) {
				test.Fatalf("CommandNotice() error = %v, want %v", err, sendErr)
			}
			wantSends := 0
			if phase == "发送失败" {
				wantSends = 1
			}
			if len(sender.messages) != wantSends {
				test.Fatalf("发送次数 = %d，want %d", len(sender.messages), wantSends)
			}
		})
	}
}

// testPNG 返回一张可完整解码的小型 PNG
func testPNG(test *testing.T) []byte {
	test.Helper()
	var output bytes.Buffer
	if err := png.Encode(&output, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		test.Fatal(err)
	}
	return output.Bytes()
}

// replyState 返回已绑定测试账号的应用状态
func replyState(test *testing.T) *runState {
	test.Helper()
	state := new(runState)
	if err := state.confirmAccount(&contacttype.Contact{Username: "bot"}); err != nil {
		test.Fatal(err)
	}
	return state
}

// replySource 返回以管理者私聊会话为来源的测试消息
func replySource() *messagetype.Message {
	return &messagetype.Message{Sender: &contacttype.Contact{Username: "owner"}}
}

type capabilityCallerFunc func(context.Context, *capabilitytype.Request) (*capabilitytype.Result, error)

func (call capabilityCallerFunc) CallCapability(ctx context.Context, request *capabilitytype.Request) (*capabilitytype.Result, error) {
	return call(ctx, request)
}

type testImageUploader struct {
	calls  int
	upload func(context.Context, *cdntype.ImageUploadMetadata, io.Reader) (*cdntype.ImageUploadResult, error)
}

func (uploader *testImageUploader) UploadImage(ctx context.Context, metadata *cdntype.ImageUploadMetadata, source io.Reader) (*cdntype.ImageUploadResult, error) {
	uploader.calls++
	if uploader.upload != nil {
		return uploader.upload(ctx, metadata, source)
	}
	return nil, errors.New("unexpected image upload")
}

type testMessageSender struct {
	messages []*messagetype.Message
	send     func(*messagetype.Message) error
}

func (sender *testMessageSender) Send(_ context.Context, message *messagetype.Message) (*messagetype.Receipt, error) {
	sender.messages = append(sender.messages, message)
	if sender.send != nil {
		if err := sender.send(message); err != nil {
			return nil, err
		}
	}
	return &messagetype.Receipt{}, nil
}

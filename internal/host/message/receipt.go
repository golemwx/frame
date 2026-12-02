package message

import (
	"math"
	"strconv"
	"time"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/util"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// receipt 转换唯一消息回执并保留真实服务端字段
func receipt(result coreport.SendResult, receiver string) (*messagetype.Receipt, error) {
	if err := checkSendResult(result); err != nil {
		return nil, err
	}
	if len(result.Receipts) != 1 {
		return nil, status.Error(codes.Internal, "Core 未返回唯一的消息回执")
	}
	item := result.Receipts[0]
	if item.Receiver != "" && item.Receiver != receiver {
		return nil, status.Error(codes.Internal, "Core 回执接收者与请求不一致")
	}
	id := item.NewID
	if id == nil {
		id = item.ID
	}
	if id == nil || *id == 0 {
		return nil, status.Error(codes.Internal, "Core 消息回执缺少服务端 ID")
	}

	clientID := ""
	if item.ClientID.Number != nil {
		clientID = strconv.FormatUint(*item.ClientID.Number, 10)
	} else if item.ClientID.Text != nil {
		clientID = *item.ClientID.Text
	}
	resultReceipt := &messagetype.Receipt{ID: *id, Receiver: receiver, ClientID: clientID}
	if item.CreateTime != nil {
		timestamp := timestamppb.New(time.Unix(*item.CreateTime, 0))
		if err := timestamp.CheckValid(); err != nil {
			return nil, status.Error(codes.Internal, "Core 消息创建时间无效")
		}
		resultReceipt.Timestamp = timestamp
	}
	if item.Media != nil {
		media, err := receiptMedia(item.Media)
		if err != nil {
			return nil, err
		}
		resultReceipt.Media = media
	}
	return resultReceipt, nil
}

// checkSendResult 校验发送响应及所有逐项状态
func checkSendResult(result coreport.SendResult) error {
	if result.Result.Code != 0 {
		return status.Error(codes.Unknown, "Core 消息发送失败")
	}
	if result.Result.BaseResponse != nil {
		if result.Result.BaseResponse.Code == nil {
			return status.Error(codes.Internal, "Core 消息响应缺少业务状态")
		}
		if *result.Result.BaseResponse.Code != 0 {
			return status.Error(codes.Unknown, "Core 消息发送失败")
		}
	}
	if result.Result.Raw != nil {
		if result.Result.Raw.Code == nil {
			return status.Error(codes.Internal, "Core 消息响应缺少业务状态")
		}
		if *result.Result.Raw.Code != 0 {
			return status.Error(codes.Unknown, "Core 消息发送失败")
		}
		if details := result.Result.Raw.Result; details != nil {
			for _, code := range details.Codes {
				if code != 0 {
					return status.Error(codes.Unknown, "Core 消息发送失败")
				}
			}
		}
	}
	if result.Result.BaseResponse == nil && result.Result.Raw == nil {
		return status.Error(codes.Internal, "Core 消息发送响应为空")
	}
	for _, item := range result.Receipts {
		if item.Code != 0 {
			return status.Error(codes.Unknown, "Core 消息发送失败")
		}
	}
	return nil
}

// receiptMedia 转换消息回执中的媒体引用
func receiptMedia(input *coreport.MediaResult) (*messagetype.Media, error) {
	media := &messagetype.Media{}
	media.FileID = util.DerefOr(input.FileID, "")
	media.AesKey = util.DerefOr(input.AESKey, "")
	media.MD5 = util.DerefOr(input.MD5, "")
	size := util.DerefOr(input.Size, uint64(0))
	if size > math.MaxInt64 {
		return nil, status.Error(codes.Internal, "Core 回执媒体大小超出 SDK 范围")
	}
	media.Size = int64(size)
	media.Format = util.DerefOr(input.Format, "")
	fileType := util.DerefOr(input.FileType, uint32(0))
	if fileType > math.MaxInt32 {
		return nil, status.Error(codes.Internal, "Core 回执媒体类型超出 SDK 范围")
	}
	media.FileType = int32(fileType)
	media.Head256MD5 = util.DerefOr(input.Head256MD5, "")
	media.EncryptVersion = util.DerefOr(input.EncryptVersion, int32(0))
	if err := copyInt32(&media.Width, input.Width); err != nil {
		return nil, err
	}
	if err := copyInt32(&media.Height, input.Height); err != nil {
		return nil, err
	}
	media.NewMD5 = util.DerefOr(input.NewMD5, "")
	media.VideoFileID = util.DerefOr(input.VideoFileID, "")
	return media, nil
}

// copyInt32 检查范围后复制回执数值
func copyInt32(target *int32, source *uint32) error {
	value := util.DerefOr(source, uint32(0))
	if value > math.MaxInt32 {
		return status.Error(codes.Internal, "Core 回执媒体字段超出 SDK 范围")
	}
	*target = int32(value)
	return nil
}

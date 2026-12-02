package message

import (
	"math"
	"strconv"

	"github.com/golemwx/frame/internal/coreport"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	recordText          int32 = 1  // 文本条目
	recordImage         int32 = 2  // 图片条目
	recordVideo         int32 = 4  // 视频条目
	recordLocation      int32 = 6  // 位置条目
	recordFile          int32 = 8  // 文件条目
	recordAnimatedEmoji int32 = 37 // 动画表情条目
)

// noteParams 转换笔记条目与明确的主文档资源
func noteParams(note *messagetype.Note) (coreport.Note, error) {
	items, err := recordItems(note.GetItems())
	if err != nil {
		return coreport.Note{}, err
	}

	params := coreport.Note{
		Title: note.GetTitle(), Description: note.GetDescription(),
		Author: note.GetAuthor(), Editor: note.GetEditor(), Items: items,
	}
	if editTime := note.GetEditTime(); editTime != nil {
		if err := editTime.CheckValid(); err != nil || editTime.Nanos != 0 || editTime.Seconds < 0 || editTime.Seconds > math.MaxUint32 {
			return coreport.Note{}, status.Error(codes.InvalidArgument, "笔记编辑时间超出 Core 范围")
		}
		params.EditTime = uint32(editTime.Seconds)
	}
	if note.GetHTML() != nil {
		media, err := recordMedia(note.GetHTML())
		if err != nil {
			return coreport.Note{}, err
		}
		params.HTML = media
	}
	return params, nil
}

// recordParams 转换合并聊天记录与来源场景
func recordParams(record *messagetype.Record) (coreport.Record, error) {
	items, err := recordItems(record.GetItems())
	if err != nil {
		return coreport.Record{}, err
	}
	if record.GetFromScene() < 0 {
		return coreport.Record{}, status.Error(codes.InvalidArgument, "聊天记录来源场景无效")
	}
	return coreport.Record{
		Title: record.GetTitle(), Description: record.GetDescription(),
		FromScene: uint32(record.GetFromScene()), IsChatRoom: record.GetIsChatRoom(), Items: items,
	}, nil
}

// recordItems 将 SDK 条目显式映射为 Core 记录类型
func recordItems(items []*messagetype.RecordItem) ([]coreport.RecordItem, error) {
	result := make([]coreport.RecordItem, 0, len(items))
	for _, item := range items {
		if item == nil || item.GetMessage() == nil {
			return nil, status.Error(codes.InvalidArgument, "记录条目缺少消息资料")
		}
		message := item.GetMessage()
		if item.GetLocalID() < 0 || uint64(item.GetLocalID()) > math.MaxUint32 {
			return nil, status.Error(codes.InvalidArgument, "记录条目本地消息 ID 超出 Core 范围")
		}
		entry := coreport.RecordItem{
			DataID: item.GetDataID(), DataSourceID: item.GetDataSourceID(), HTMLID: item.GetHTMLID(),
			Description: item.GetDescription(), Title: item.GetTitle(), LocalID: uint32(item.GetLocalID()),
			Sender: item.GetSender(), MessageUUID: item.GetMessageUUID(), SourceHeadURL: item.GetSourceHeadURL(),
			SourceName: item.GetSourceName(), SourceTime: item.GetSourceTime(),
		}
		id := item.GetNewMsgID()
		if id == 0 {
			id = message.GetID()
		}
		if id != 0 {
			entry.NewMessageID = strconv.FormatUint(id, 10)
		}
		// SDK 允许只用 oneof 构造记录条目；显式声明类型时仍检查一致性
		hasType := message.GetType() != nil
		code := message.GetType().GetCode()
		switch data := message.GetData().(type) {
		case *messagetype.Message_Text:
			if data.Text == nil || (hasType && code != 1 && code != 2) {
				return nil, invalidPayload()
			}
			entry.DataType = recordText
			entry.Description = data.Text.GetContent()
		case *messagetype.Message_Image:
			if data.Image == nil || (hasType && code != 3) {
				return nil, invalidPayload()
			}
			entry.DataType = recordImage
			var err error
			entry.Media, err = recordMedia(data.Image.GetMedia())
			if err != nil {
				return nil, err
			}
			if err := setRecordThumb(entry.Media, data.Image.GetThumb()); err != nil {
				return nil, err
			}
		case *messagetype.Message_Video:
			if data.Video == nil || (hasType && code != 43) {
				return nil, invalidPayload()
			}
			entry.DataType = recordVideo
			var err error
			entry.Media, err = recordMedia(data.Video.GetMedia())
			if err != nil {
				return nil, err
			}
			duration := data.Video.GetDuration()
			if math.IsNaN(duration) || math.IsInf(duration, 0) || duration < 0 || math.Ceil(duration) > math.MaxUint32 {
				return nil, status.Error(codes.InvalidArgument, "记录视频时长无效")
			}
			entry.Media.Duration = duration
			if err := setRecordThumb(entry.Media, data.Video.GetThumb()); err != nil {
				return nil, err
			}
		case *messagetype.Message_Position:
			if data.Position == nil || (hasType && code != 48) {
				return nil, invalidPayload()
			}
			position := data.Position
			if math.IsNaN(float64(position.GetLat())) || math.IsNaN(float64(position.GetLon())) ||
				math.IsInf(float64(position.GetLat()), 0) || math.IsInf(float64(position.GetLon()), 0) ||
				position.GetLat() < -90 || position.GetLat() > 90 || position.GetLon() < -180 || position.GetLon() > 180 || position.GetScale() < 0 {
				return nil, status.Error(codes.InvalidArgument, "记录位置坐标或缩放级别无效")
			}
			entry.DataType = recordLocation
			entry.Location = &coreport.RecordPosition{
				Label: position.GetLabel(), Latitude: float64(position.GetLat()), Longitude: float64(position.GetLon()),
				Scale: uint32(position.GetScale()), Name: position.GetName(), POIID: position.GetPoiID(), FromPOIList: position.GetFromPoiList(),
			}
		case *messagetype.Message_File:
			if data.File == nil || (hasType && code != 6 && code != 4906) {
				return nil, invalidPayload()
			}
			entry.DataType = recordFile
			if name := data.File.GetName(); name != "" {
				entry.Title = name
			}
			var err error
			entry.Media, err = recordMedia(data.File.GetMedia())
			if err != nil {
				return nil, err
			}
		case *messagetype.Message_Emoji:
			if data.Emoji == nil || (hasType && code != 47) {
				return nil, invalidPayload()
			}
			entry.DataType = recordAnimatedEmoji
			var err error
			entry.Emoji, err = recordEmoji(data.Emoji)
			if err != nil {
				return nil, err
			}
		case nil:
			return nil, status.Error(codes.InvalidArgument, "记录条目消息缺少内容载荷")
		default:
			return nil, status.Error(codes.Unimplemented, "聊天记录条目类型暂不支持")
		}
		if item.GetDatatype() != 0 && item.GetDatatype() != entry.DataType {
			return nil, status.Error(codes.InvalidArgument, "记录条目 datatype 与内容类型不匹配")
		}
		if created := item.GetCreateTime(); created != nil {
			if err := created.CheckValid(); err != nil || created.Nanos != 0 || created.Seconds < 0 || created.Seconds > math.MaxUint32 {
				return nil, status.Error(codes.InvalidArgument, "记录条目创建时间超出 Core 范围")
			}
			entry.CreateTime = uint32(created.Seconds)
		}
		if source := item.GetSource(); source != nil {
			entry.Source = &coreport.RecordSource{
				FromUser: source.GetFromUser(), RealChatName: source.GetRealChatName(),
				HashUsername: source.GetHashUsername(),
			}
		}
		result = append(result, entry)
	}
	return result, nil
}

// recordMedia 转换记录媒体正文引用
func recordMedia(media *messagetype.Media) (*coreport.RecordMedia, error) {
	if media == nil {
		return nil, status.Error(codes.InvalidArgument, "记录条目缺少媒体资料")
	}
	if media.GetSize() < 0 || media.GetWidth() < 0 || media.GetHeight() < 0 || media.GetFileType() < 0 || media.GetEncryptVersion() < 0 {
		return nil, status.Error(codes.InvalidArgument, "记录媒体字段不能为负数")
	}
	return &coreport.RecordMedia{
		FileID: media.GetFileID(), AESKey: media.GetAesKey(), Size: uint64(media.GetSize()), MD5: media.GetMD5(),
		Head256MD5: media.GetHead256MD5(), Format: media.GetFormat(), FileType: uint32(media.GetFileType()),
		EncryptVersion: uint32(media.GetEncryptVersion()),
	}, nil
}

// setRecordThumb 独立复制记录缩略图的资源与尺寸
func setRecordThumb(result *coreport.RecordMedia, thumb *messagetype.Media) error {
	if thumb == nil {
		return nil
	}
	if thumb.GetSize() < 0 || thumb.GetWidth() < 0 || thumb.GetHeight() < 0 || thumb.GetFileType() < 0 || thumb.GetEncryptVersion() < 0 {
		return status.Error(codes.InvalidArgument, "记录缩略图字段不能为负数")
	}
	result.ThumbID = thumb.GetFileID()
	result.ThumbAESKey = thumb.GetAesKey()
	result.ThumbSize = uint64(thumb.GetSize())
	result.ThumbMD5 = thumb.GetMD5()
	result.ThumbHead256MD5 = thumb.GetHead256MD5()
	result.ThumbWidth = uint32(thumb.GetWidth())
	result.ThumbHeight = uint32(thumb.GetHeight())
	result.ThumbFileType = uint32(thumb.GetFileType())
	return nil
}

// recordEmoji 转换动画表情并拒绝负数字段
func recordEmoji(emoji *messagetype.Emoji) (*coreport.RecordEmoji, error) {
	if emoji.GetType() < 0 || emoji.GetGameType() < 0 || emoji.GetGameContent() < 0 ||
		emoji.GetShowRewardTips() < 0 || emoji.GetWidth() < 0 || emoji.GetHeight() < 0 {
		return nil, status.Error(codes.InvalidArgument, "记录表情字段不能为负数")
	}
	result := &coreport.RecordEmoji{
		Type: uint32(emoji.GetType()), GameType: uint32(emoji.GetGameType()),
		GameContent: uint32(emoji.GetGameContent()), URL: emoji.GetExternURL(), EncryptURL: emoji.GetEncryptURL(),
		ExternURL: emoji.GetExternURL(), ExternMD5: emoji.GetExternMD5(), ShowRewardTips: uint32(emoji.GetShowRewardTips()),
		Width: uint32(emoji.GetWidth()), Height: uint32(emoji.GetHeight()),
	}
	if media := emoji.GetMedia(); media != nil {
		if media.GetFileID() != "" {
			result.URL = media.GetFileID()
		}
		result.MD5 = media.GetMD5()
		result.AESKey = media.GetAesKey()
	}
	if result.MD5 == "" {
		result.MD5 = emoji.GetExternMD5()
	}
	return result, nil
}

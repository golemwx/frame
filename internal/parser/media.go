package parser

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/golemwx/frame/internal/coreport"
	messagebusiness "github.com/golemwx/sdk/business/message"
	contacttype "github.com/golemwx/sdk/types/contact"
	messagetype "github.com/golemwx/sdk/types/message"
)

// messageXMLValidator 复用只读校验规则，可供并行消息解析使用
var messageXMLValidator = validator.New()

// parseMediaContent 提取媒体和名片中明确提供的字段，不下载资源
func parseMediaContent(message *messagetype.Message, input coreport.IncomingMessage) {
	switch input.Type {
	case messagebusiness.TypeImage.Code:
		var data imageMessageXML
		if decodeMessageElement(input.Content, "img", &data) != nil {
			return
		}

		media := &messagetype.Media{
			FileID: data.FileID, AesKey: data.AESKey, MD5: data.MD5,
			Size: data.Size, EncryptVersion: data.EncryptVersion,
			Width: data.Width, Height: data.Height,
		}
		if data.FileID == "" && data.BigFileID != "" {
			media.FileID, media.Size = data.BigFileID, data.BigSize
		}
		message.Data = &messagetype.Message_Image{Image: &messagetype.Image{
			Media: media, Thumb: data.thumbnailXML.media(data.AESKey),
		}}

	case messagebusiness.TypeVoice.Code:
		var data voiceMessageXML
		if decodeMessageElement(input.Content, "voicemsg", &data) != nil {
			return
		}

		message.Data = &messagetype.Message_Voice{Voice: &messagetype.Voice{
			Media: &messagetype.Media{
				FileID: data.FileID, AesKey: data.AESKey, MD5: data.MD5, Size: data.Size,
			},
			Duration: data.Duration, Format: data.Format, Content: data.Content,
		}}

	case messagebusiness.TypeVideo.Code, messagebusiness.TypeTinyVideo.Code:
		var data videoMessageXML
		if decodeMessageElement(input.Content, "videomsg", &data) != nil {
			return
		}

		message.Data = &messagetype.Message_Video{Video: &messagetype.Video{
			Media: &messagetype.Media{
				FileID: data.FileID, AesKey: data.AESKey, MD5: data.MD5, NewMD5: data.NewMD5,
				Size: data.Size, EncryptVersion: data.EncryptVersion,
				Width: data.Width, Height: data.Height,
			},
			Thumb: data.thumbnailXML.media(data.AESKey), Duration: data.Duration,
		}}

	case messagebusiness.TypeEmoji.Code:
		var data emojiMessageXML
		if decodeMessageElement(input.Content, "emoji", &data) != nil {
			return
		}

		message.Data = &messagetype.Message_Emoji{Emoji: &messagetype.Emoji{
			Media: &messagetype.Media{
				FileID: restoreEmojiURL(data.URL), AesKey: data.AESKey, MD5: data.MD5, Size: data.Size,
				Width: data.Width, Height: data.Height,
			},
			Desc: data.Description, EncryptURL: restoreEmojiURL(data.EncryptURL),
			ExternMD5: data.ExternMD5, ExternURL: restoreEmojiURL(data.ExternURL),
			GameContent: data.GameContent, GameType: data.GameType,
			Height: data.Height, Width: data.Width, Type: data.Type,
			ShowRewardTips: data.ShowRewardTips,
		}}
		if data.Description != "" {
			message.Content = data.Description
		}

	case messagebusiness.TypeLocation.Code:
		var data positionMessageXML
		if decodeMessageElement(input.Content, "location", &data) != nil {
			return
		}

		message.Data = &messagetype.Message_Position{Position: &messagetype.Position{
			Label: data.Label, Lon: data.Longitude, Lat: data.Latitude,
			Name: data.Name, PoiID: data.POIID, Scale: data.Scale, FromPoiList: data.FromPOIList,
		}}
		message.Content = firstXMLString(data.Label, data.Name, message.GetContent())

	case messagebusiness.TypePersonalCard.Code, messagebusiness.TypeBusinessCard.Code:
		var data nameCardMessageXML
		if decodeMessageElement(input.Content, "msg", &data) != nil {
			return
		}

		contact := &contacttype.Contact{
			Username: data.Username, Nickname: data.Nickname, Alias: data.Alias,
		}
		if data.SmallAvatar != "" || data.LargeAvatar != "" {
			contact.Avatar = &contacttype.Avatar{Small: data.SmallAvatar, Large: data.LargeAvatar}
		}
		message.Data = &messagetype.Message_NameCard{NameCard: &messagetype.NameCard{
			Username: data.Username, Nickname: data.Nickname, Alias: data.Alias,
			Scene: data.Scene, Ticket: data.Ticket, Contact: contact,
		}}
		message.Content = firstXMLString(data.Nickname, data.Username, message.GetContent())
	}
}

// restoreEmojiURL 还原消息载荷中混淆的 HTTP 协议分隔符
func restoreEmojiURL(value string) string {
	return strings.NewReplacer("http*#*//", "http://", "https*#*//", "https://").Replace(value)
}

// decodeMessageElement 读取根节点或 msg 下的唯一目标节点，并拒绝损坏及越界字段
func decodeMessageElement(content, element string, target any) error {
	root, err := validateMessageXML(content)
	if err != nil {
		return err
	}
	if root != element && root != "msg" {
		return fmt.Errorf("消息 XML 缺少 %s 节点", element)
	}

	decoder := xml.NewDecoder(strings.NewReader(content))
	depth, found := 0, false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		switch value := token.(type) {
		case xml.StartElement:
			if value.Name.Local == element && (depth == 0 || depth == 1 && root == "msg") {
				if found {
					return fmt.Errorf("消息 XML 包含多个 %s 节点", element)
				}
				if err := decoder.DecodeElement(target, &value); err != nil {
					return err
				}
				found = true
				continue
			}
			depth++
		case xml.EndElement:
			depth--
		}
	}
	if !found {
		return fmt.Errorf("消息 XML 缺少 %s 节点", element)
	}
	return messageXMLValidator.Struct(target)
}

// media 转换独立缩略图，未提供缩略图字段时保持缺失
func (thumb thumbnailXML) media(sharedKey string) *messagetype.Media {
	if thumb.FileID == "" && thumb.AESKey == "" && thumb.Size == 0 && thumb.Width == 0 && thumb.Height == 0 {
		return nil
	}
	return &messagetype.Media{
		FileID: thumb.FileID, AesKey: firstXMLString(thumb.AESKey, sharedKey),
		Size: thumb.Size, Width: thumb.Width, Height: thumb.Height,
	}
}

// thumbnailXML 保存图片和视频共用的缩略图属性
type thumbnailXML struct {
	FileID string `xml:"cdnthumburl,attr"`                     // 缩略图 CDN 标识
	AESKey string `xml:"cdnthumbaeskey,attr"`                  // 独立缩略图密钥
	Size   int64  `xml:"cdnthumblength,attr" validate:"gte=0"` // 缩略图字节数
	Width  int32  `xml:"cdnthumbwidth,attr" validate:"gte=0"`  // 缩略图宽度
	Height int32  `xml:"cdnthumbheight,attr" validate:"gte=0"` // 缩略图高度
}

// imageMessageXML 保存图片正文和缩略图属性
type imageMessageXML struct {
	thumbnailXML          // 独立缩略图属性
	FileID         string `xml:"cdnmidimgurl,attr"`              // 中图 CDN 标识
	BigFileID      string `xml:"cdnbigimgurl,attr"`              // 原图 CDN 标识
	AESKey         string `xml:"aeskey,attr"`                    // 正文密钥
	MD5            string `xml:"md5,attr"`                       // 正文摘要
	Size           int64  `xml:"length,attr" validate:"gte=0"`   // 中图字节数
	BigSize        int64  `xml:"hdlength,attr" validate:"gte=0"` // 原图字节数
	EncryptVersion int32  `xml:"encryver,attr" validate:"gte=0"` // 加密版本
	Width          int32  `xml:"width,attr" validate:"gte=0"`    // 正文宽度
	Height         int32  `xml:"height,attr" validate:"gte=0"`   // 正文高度
}

// voiceMessageXML 保存语音资源和时长，时长保持毫秒单位
type voiceMessageXML struct {
	FileID   string  `xml:"voiceurl,attr"`                               // 语音资源标识
	AESKey   string  `xml:"aeskey,attr"`                                 // 资源密钥
	MD5      string  `xml:"md5,attr"`                                    // 正文摘要
	Size     int64   `xml:"length,attr" validate:"gte=0"`                // 语音字节数
	Duration int32   `xml:"voicelength,attr" validate:"gte=0"`           // 时长，毫秒
	Format   *int32  `xml:"voiceformat,attr" validate:"omitempty,gte=0"` // 已提供的格式，包括明确零值
	Content  *string `xml:"voicetrans"`                                  // 已提供的转写文本
}

// videoMessageXML 保存视频资源和封面属性，时长保持秒单位
type videoMessageXML struct {
	thumbnailXML           // 独立封面属性
	FileID         string  `xml:"cdnvideourl,attr"`                                            // 视频 CDN 标识
	AESKey         string  `xml:"aeskey,attr"`                                                 // 视频密钥
	MD5            string  `xml:"md5,attr"`                                                    // 正文摘要
	NewMD5         string  `xml:"newmd5,attr"`                                                 // 新格式摘要
	Size           int64   `xml:"length,attr" validate:"gte=0"`                                // 视频字节数
	Duration       float64 `xml:"playlength,attr" validate:"gte=0,lte=1.7976931348623157e308"` // 时长，秒
	EncryptVersion int32   `xml:"encryver,attr" validate:"gte=0"`                              // 加密版本
	Width          int32   `xml:"width,attr" validate:"gte=0"`                                 // 视频宽度
	Height         int32   `xml:"height,attr" validate:"gte=0"`                                // 视频高度
}

// emojiMessageXML 保存表情原文中的资源、尺寸和游戏属性
type emojiMessageXML struct {
	MD5            string `xml:"md5,attr"`                             // 表情摘要
	Size           int64  `xml:"len,attr" validate:"gte=0"`            // 表情字节数
	URL            string `xml:"cdnurl,attr"`                          // 普通资源地址
	AESKey         string `xml:"aeskey,attr"`                          // 资源密钥
	Description    string `xml:"desc,attr"`                            // 表情描述
	EncryptURL     string `xml:"encrypturl,attr"`                      // 加密资源地址
	ExternURL      string `xml:"externurl,attr"`                       // 外部资源地址
	ExternMD5      string `xml:"externmd5,attr"`                       // 外部资源摘要
	Type           int32  `xml:"type,attr" validate:"gte=0"`           // 表情类型
	GameType       int32  `xml:"gametype,attr" validate:"gte=0"`       // 游戏类型
	GameContent    int32  `xml:"gamecontent,attr" validate:"gte=0"`    // 游戏内容类型
	ShowRewardTips int32  `xml:"showrewardtips,attr" validate:"gte=0"` // 奖励提示标志
	Width          int32  `xml:"width,attr" validate:"gte=0"`          // 表情宽度
	Height         int32  `xml:"height,attr" validate:"gte=0"`         // 表情高度
}

// positionMessageXML 保存位置卡片中的坐标和 POI 字段
type positionMessageXML struct {
	Label       string  `xml:"label,attr"`                         // 位置标签
	Longitude   float32 `xml:"y,attr" validate:"gte=-180,lte=180"` // 经度
	Latitude    float32 `xml:"x,attr" validate:"gte=-90,lte=90"`   // 纬度
	Name        string  `xml:"poiname,attr"`                       // 地点名称
	POIID       string  `xml:"poiid,attr"`                         // POI 标识
	Scale       int32   `xml:"scale,attr" validate:"gte=0"`        // 地图缩放级别
	FromPOIList bool    `xml:"isFromPoiList,attr"`                 // 是否来自 POI 列表
}

// nameCardMessageXML 保存名片身份、票据及明确头像信息
type nameCardMessageXML struct {
	Username    string  `xml:"username,attr"`                         // 用户名或 v3
	Nickname    string  `xml:"nickname,attr"`                         // 昵称
	Alias       string  `xml:"alias,attr"`                            // 微信号
	Scene       *int32  `xml:"scene,attr" validate:"omitempty,gte=0"` // 来源场景
	Ticket      *string `xml:"ticket,attr"`                           // v4 申请票据
	SmallAvatar string  `xml:"smallheadimgurl,attr"`                  // 小头像
	LargeAvatar string  `xml:"bigheadimgurl,attr"`                    // 大头像
}

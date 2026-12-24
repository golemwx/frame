package parser

import (
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/golemwx/frame/internal/coreport"
	messagebusiness "github.com/golemwx/sdk/business/message"
	"github.com/golemwx/sdk/topic"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	maxMessageXMLSize   = 1 << 20 // 单条消息 XML 的最大字节数
	maxMessageXMLDepth  = 64      // XML 最大嵌套层数
	maxMessageXMLTokens = 16_384  // XML 最大 token 数
)

// parseMessageContent 填充已知消息载荷，解析失败时保留原始消息
func parseMessageContent(message *messagetype.Message, input coreport.IncomingMessage) {
	if message == nil {
		return
	}

	switch input.Type {
	case messagebusiness.TypeText.Code:
		if text := message.GetText(); text != nil {
			text.Content = input.Content
			var source struct {
				AtUsers string `xml:"atuserlist"` // 明确提及的用户名列表
			}
			if decodeMessageElement(input.Source, "msgsource", &source) == nil {
				for username := range strings.SplitSeq(source.AtUsers, ",") {
					if username = strings.TrimSpace(username); username != "" {
						text.Reminds = append(text.Reminds, username)
					}
				}
			}
		}
	case messagebusiness.TypeImage.Code,
		messagebusiness.TypeVoice.Code,
		messagebusiness.TypePersonalCard.Code,
		messagebusiness.TypeBusinessCard.Code,
		messagebusiness.TypeVideo.Code,
		messagebusiness.TypeTinyVideo.Code,
		messagebusiness.TypeEmoji.Code,
		messagebusiness.TypeLocation.Code:
		parseMediaContent(message, input)
	case messagebusiness.TypeAppCard.Code:
		parseAppCard(message, input.Content)
	case messagebusiness.TypeFile.Code,
		messagebusiness.TypeFileAttach.Code,
		messagebusiness.TypeFileNotify.Code,
		messagebusiness.TypeLink.Code,
		messagebusiness.TypeChatRecord.Code,
		messagebusiness.TypeNote.Code,
		messagebusiness.TypeMiniProgram.Code,
		messagebusiness.TypeFinder.Code,
		messagebusiness.TypeQuote.Code,
		messagebusiness.TypeMusic.Code:
		if app, ok := decodeAppMessage(input.Content); ok {
			parseKnownAppSubtype(message, app, input.Content)
		}
	case messagebusiness.TypeSystemNotify.Code,
		messagebusiness.TypeSystem.Code,
		messagebusiness.TypeSystemTip.Code:
		parseSystemContent(message, input.Content)
	}
}

// parseAppCard 按明确的应用子类型设置 SDK 消息类型和载荷
func parseAppCard(message *messagetype.Message, content string) {
	app, ok := decodeAppMessage(content)
	if !ok {
		return
	}

	subtype, err := strconv.ParseInt(strings.TrimSpace(app.Type), 10, 32)
	if err != nil {
		return
	}
	message.Data = &messagetype.Message_AppCard{AppCard: &messagetype.AppCard{
		Type: int32(subtype),
		XML:  content,
	}}
	parseKnownAppSubtype(message, app, content)
}

// parseKnownAppSubtype 用已确认的应用子类型填写 SDK 消息载荷
func parseKnownAppSubtype(message *messagetype.Message, app appMessageXML, content string) {
	subtype, err := strconv.ParseInt(strings.TrimSpace(app.Type), 10, 32)
	if err != nil {
		return
	}
	if app.Title != "" {
		message.Content = app.Title
	} else if app.Description != "" {
		message.Content = app.Description
	}

	switch subtype {
	case 5:
		setMessageType(message, &messagebusiness.TypeLink)
		message.Data = &messagetype.Message_Link{Link: &messagetype.Link{
			Title:    app.Title,
			Desc:     app.Description,
			URL:      app.URL,
			ThumbURL: optionalXMLString(app.ThumbURL),
		}}
	case 6, 74:
		file, err := appFile(app)
		if err != nil {
			return
		}
		if subtype == 6 {
			setMessageType(message, &messagebusiness.TypeFileAttach)
		} else {
			setMessageType(message, &messagebusiness.TypeFileNotify)
		}
		message.Data = &messagetype.Message_File{File: file}
	case 19:
		setMessageType(message, &messagebusiness.TypeChatRecord)
		message.Data = &messagetype.Message_Record{Record: appRecord(app)}
	case 24:
		setMessageType(message, &messagebusiness.TypeNote)
		message.Data = &messagetype.Message_Note{Note: appNote(app)}
	case 33, 36:
		setMessageType(message, &messagebusiness.TypeMiniProgram)
		message.Data = &messagetype.Message_MiniProgram{MiniProgram: &messagetype.MiniProgram{
			Title:                      app.Title,
			Description:                app.Description,
			URL:                        app.URL,
			ThumbURL:                   app.ThumbURL,
			Username:                   app.WeApp.Username,
			AppID:                      app.WeApp.AppID,
			AppServiceType:             app.WeApp.AppServiceType,
			SinglePageModeSecurityFlag: app.WeApp.SecurityFlag,
		}}
		if app.WeApp.AppServiceType == 0 {
			message.GetMiniProgram().AppServiceType = app.WeApp.Type
		}
		if page := app.WeApp.VideoPage; page != nil {
			message.GetMiniProgram().VideoPageInfo = &messagetype.MiniProgramVideoPageInfo{
				ThumbWidth: page.ThumbWidth, ThumbHeight: page.ThumbHeight, FromOpenSdk: page.FromOpenSDK,
			}
		}
	case 51:
		setMessageType(message, &messagebusiness.TypeFinder)
		message.Data = &messagetype.Message_Finder{Finder: appFinder(app)}
	case 57:
		setMessageType(message, &messagebusiness.TypeQuote)
		message.Data = nil
		message.Quote = appQuote(app.Refer)
	case 76:
		setMessageType(message, &messagebusiness.TypeMusic)
		message.Data = &messagetype.Message_Music{Music: &messagetype.Music{
			AppID:       app.AppID,
			Title:       app.Title,
			Description: app.Description,
			Artist:      app.MusicShare.Artist,
			URL:         app.URL,
			AudioURL:    app.DataURL,
			CoverURL:    firstXMLString(app.MusicShare.CoverURL, app.AlbumURL),
			Lyric:       app.Lyric,
			Mid:         app.MusicShare.MID,
		}}
	case 2000, 2001:
		parsePaymentCard(message, app)
	default:
		setMessageType(message, &messagebusiness.TypeAppCard)
		message.Data = &messagetype.Message_AppCard{AppCard: &messagetype.AppCard{
			Type: int32(subtype),
			XML:  content,
		}}
	}
}

// parseSystemContent 将明确标注的撤回和拍一拍通知映射为对应 SDK 载荷
func parseSystemContent(message *messagetype.Message, content string) {
	system, ok := decodeSystemMessage(content)
	if !ok {
		return
	}

	if system.Revoke != nil {
		conversation := strings.TrimSpace(system.Revoke.Conversation)
		messageID, err := parseRevokeMessageID(system.Revoke)
		if conversation == "" || err != nil || messageID == 0 {
			return
		}

		setMessageTopic(message, topic.MessageRevoked)
		message.Data = &messagetype.Message_System{System: &messagetype.System{
			Data: &messagetype.System_Revoke{Revoke: &messagetype.Revoke{
				Conversation: conversation,
				MessageID:    messageID,
			}},
		}}
		return
	}

	if system.Pat == nil {
		return
	}
	conversation := strings.TrimSpace(system.Pat.Chatroom)
	from := strings.TrimSpace(system.Pat.From)
	to := strings.TrimSpace(system.Pat.To)
	if conversation == "" || from == "" || to == "" {
		return
	}

	setMessageTopic(message, topic.MessagePat)
	message.Data = &messagetype.Message_Pat{Pat: &messagetype.Pat{
		Conversation: conversation,
		From:         from,
		To:           to,
	}}
}

// decodeAppMessage 读取 appmsg 根节点或 msg 下的 appmsg 节点
func decodeAppMessage(content string) (appMessageXML, bool) {
	var app appMessageXML
	err := decodeMessageElement(content, "appmsg", &app)
	return app, err == nil && strings.TrimSpace(app.Type) != ""
}

// decodeSystemMessage 读取 sysmsg 根节点或 msg 下的 sysmsg 节点
func decodeSystemMessage(content string) (systemMessageXML, bool) {
	var system systemMessageXML
	err := decodeMessageElement(content, "sysmsg", &system)
	return system, err == nil && (system.Revoke != nil || system.Pat != nil)
}

// validateMessageXML 限制消息 XML 的大小、嵌套深度和解析 token 数
func validateMessageXML(content string) (string, error) {
	if content == "" || len(content) > maxMessageXMLSize {
		return "", fmt.Errorf("消息 XML 为空或超过 %d 字节", maxMessageXMLSize)
	}

	decoder := xml.NewDecoder(strings.NewReader(content))
	depth, tokens, roots := 0, 0, 0
	root := ""
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("解析消息 XML: %w", err)
		}
		tokens++
		if tokens > maxMessageXMLTokens {
			return "", fmt.Errorf("消息 XML 超过 %d 个 token", maxMessageXMLTokens)
		}

		switch value := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				root = value.Name.Local
			}
			depth++
			if depth > maxMessageXMLDepth {
				return "", fmt.Errorf("消息 XML 嵌套超过 %d 层", maxMessageXMLDepth)
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && strings.TrimSpace(string(value)) != "" {
				return "", fmt.Errorf("消息 XML 根节点外包含文本")
			}
		case xml.Directive:
			return "", fmt.Errorf("消息 XML 不允许包含 directive")
		}
	}

	if roots != 1 || depth != 0 {
		return "", fmt.Errorf("消息 XML 必须且只能包含一个完整根节点")
	}
	return root, nil
}

// appFile 转换 XML 中明确给出的文件信息
func appFile(app appMessageXML) (*messagetype.File, error) {
	file := &messagetype.File{Name: optionalXMLString(app.Title)}
	if app.Attach.FileID == "" && app.Attach.AESKey == "" && app.Attach.Size == "" &&
		app.Attach.FileExt == "" && app.Attach.EncryptVersion == "" && app.MD5 == "" {
		return file, nil
	}

	media := &messagetype.Media{
		FileID: app.Attach.FileID,
		AesKey: app.Attach.AESKey,
		MD5:    app.MD5,
		Format: app.Attach.FileExt,
	}
	if app.Attach.Size != "" {
		size, err := strconv.ParseInt(strings.TrimSpace(app.Attach.Size), 10, 64)
		if err != nil || size < 0 {
			return nil, errors.New("文件大小无效")
		}
		media.Size = size
	}
	if app.Attach.EncryptVersion != "" {
		version, err := strconv.ParseInt(strings.TrimSpace(app.Attach.EncryptVersion), 10, 32)
		if err != nil || version < 0 {
			return nil, errors.New("文件加密版本无效")
		}
		media.EncryptVersion = int32(version)
	}
	file.Media = media
	return file, nil
}

// appQuote 转换已能确认服务端消息 ID 的引用消息
func appQuote(input *referMessageXML) *messagetype.Message {
	if input == nil {
		return nil
	}

	id, err := strconv.ParseUint(strings.TrimSpace(input.ServerID), 10, 64)
	if err != nil || id == 0 {
		return nil
	}
	content := input.Content.value()
	code, codeErr := strconv.ParseInt(strings.TrimSpace(input.Type), 10, 32)
	if codeErr == nil && int32(code) == messagebusiness.TypeEmoji.Code {
		if messageXML, ok := quotedEmojiXML(content); ok {
			content = messageXML
		}
	}
	quote := &messagetype.Message{
		ID:      id,
		Content: content,
		Raw:     content,
	}
	if input.FromUser != "" {
		quote.Sender = &contacttype.Contact{Username: input.FromUser}
	}
	if input.ChatUser != "" || input.DisplayName != "" {
		quote.Member = &chatroomtype.Member{
			Username:    input.ChatUser,
			DisplayName: input.DisplayName,
		}
	}
	if codeErr == nil {
		messageInput := coreport.IncomingMessage{Type: int32(code), Content: content}
		setMessageTypeAndData(quote, messageInput)
		parseMediaContent(quote, messageInput)
		if int32(code) == messagebusiness.TypeEmoji.Code && quote.GetEmoji() == nil {
			if md5 := quotedEmojiMD5(content); md5 != "" {
				quote.Data = &messagetype.Message_Emoji{Emoji: &messagetype.Emoji{
					Media: &messagetype.Media{MD5: md5}, ExternMD5: md5,
				}}
			}
		}
	}
	if created, err := strconv.ParseInt(strings.TrimSpace(input.CreateTime), 10, 64); err == nil && created > 0 {
		timestamp := timestamppb.New(time.Unix(created, 0))
		if timestamp.CheckValid() == nil {
			quote.Timestamp = timestamp
		}
	}
	return quote
}

// quotedEmojiXML 去除引用表情完整 XML 后的协议尾标记
func quotedEmojiXML(content string) (string, bool) {
	content = strings.TrimSpace(content)
	if _, err := validateMessageXML(content); err == nil {
		return content, true
	}
	if !strings.HasSuffix(content, ":0") {
		return "", false
	}
	content = strings.TrimSpace(strings.TrimSuffix(content, ":0"))
	_, err := validateMessageXML(content)
	return content, err == nil
}

// quotedEmojiMD5 从紧凑引用标识中读取表情 MD5
func quotedEmojiMD5(content string) string {
	fields := strings.Split(strings.TrimSpace(content), ":")
	if len(fields) != 6 || fields[0] == "" || fields[4] != "" {
		return ""
	}
	if _, err := strconv.ParseUint(fields[1], 10, 64); err != nil {
		return ""
	}
	if _, err := strconv.ParseUint(fields[2], 10, 32); err != nil {
		return ""
	}
	if _, err := strconv.ParseUint(fields[5], 10, 32); err != nil {
		return ""
	}
	if len(fields[3]) != 32 {
		return ""
	}
	if _, err := hex.DecodeString(fields[3]); err != nil {
		return ""
	}
	return strings.ToLower(fields[3])
}

// setMessageTopic 保留系统消息代号并覆盖为已经确认的细分主题
func setMessageTopic(message *messagetype.Message, eventTopic string) {
	if message.Type == nil {
		setMessageType(message, &messagebusiness.TypeSystem)
	}
	message.Type.Topic = eventTopic
}

// optionalXMLString 将非空 XML 值转成可选 SDK 字段
func optionalXMLString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// firstXMLString 返回第一个明确提供的 XML 值
func firstXMLString(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// appFinder 提取视频号身份、内容和媒体列表
func appFinder(app appMessageXML) *messagetype.Finder {
	finder := &messagetype.Finder{Title: app.Title, Description: app.Description, URL: app.URL}
	data := app.Finder
	if data == nil {
		return finder
	}
	finder.ObjectID, finder.ObjectNonceID = data.ObjectID, data.ObjectNonceID
	finder.FeedType, finder.MediaCount = xmlInt32(data.FeedType), xmlInt32(data.MediaCount)
	finder.Nickname, finder.Avatar, finder.Username = data.Nickname, data.Avatar, data.Username
	finder.Description = firstXMLString(data.Description, app.Description)
	finder.Title, finder.URL = firstXMLString(data.Title, app.Title), firstXMLString(data.URL, app.URL)
	finder.LiveID, finder.AuthIconURL = data.LiveID, data.AuthIconURL
	finder.AuthIconType, finder.SourceCommentScene = xmlInt32(data.AuthIconType), xmlInt32(data.SourceCommentScene)
	finder.ContactJumpInfo, finder.ContentType = data.ContactJumpInfo, data.ContentType
	finder.ShareExtInfo, finder.ForwardSource = data.ShareBypassData, data.ForwardSource
	finder.BizUsername, finder.BizNickname, finder.BizAvatar = data.BizUsername, data.BizNickname, data.BizAvatar
	finder.BizUsernameV2, finder.BizAuthIconURL = data.BizUsernameV2, data.BizAuthIconURL
	finder.BizAuthIconType, finder.EcSource, finder.IsDebug = xmlInt32(data.BizAuthIconType), data.EcSource, data.IsDebug
	for _, media := range data.Media {
		finder.Media = append(finder.Media, &messagetype.FinderMedia{
			ThumbURL: media.ThumbURL, FullCoverURL: media.FullCoverURL,
			VideoPlayDuration: media.VideoPlayDuration, URL: media.URL, CoverURL: media.CoverURL,
			Height: media.Height, Width: media.Width, MediaType: media.MediaType, FullClipInset: media.FullClipInset,
		})
	}
	return finder
}

// parsePaymentCard 仅按明确的交易、红包地址或群账单字段细分支付消息
func parsePaymentCard(message *messagetype.Message, app appMessageXML) {
	data := app.Payment
	if data == nil {
		return
	}
	if strings.TrimSpace(app.Type) == "2000" {
		if data.TransferID == "" || data.TransactionID == "" {
			return
		}
		message.Data = &messagetype.Message_Transfer{Transfer: &messagetype.Transfer{
			Title: app.Title, Description: app.Description, URL: app.URL, ThumbURL: app.ThumbURL,
			ToUsername: data.ToUsername, TransactionID: data.TransactionID, TransferID: data.TransferID,
			InvalidTime: xmlTimestamp(data.InvalidTime),
		}}
		setMessageTopic(message, topic.MessageTransfer)
		return
	}

	card := &messagetype.PaymentCard{
		Title: app.Title, Description: app.Description, URL: firstXMLString(data.URL, app.URL),
		ThumbURL: app.ThumbURL, TemplateID: data.TemplateID, IconURL: data.IconURL,
		ReceiverTitle: data.ReceiverTitle, SenderTitle: data.SenderTitle, SceneText: data.SceneText,
		SenderDescription: data.SenderDescription, ReceiverDescription: data.ReceiverDescription,
		NativeURL: data.NativeURL, SceneID: xmlInt32(data.SceneID), InnerType: xmlInt32(data.InnerType),
		InvalidTime: xmlTimestamp(data.InvalidTime), LocalLogoIcon: data.LocalLogoIcon,
	}
	if group := data.Group; group != nil && group.BillNo != "" {
		message.Data = &messagetype.Message_GroupCollection{GroupCollection: &messagetype.GroupCollection{
			Card: card, Detail: &messagetype.GroupCollectionDetail{
				BillNo: group.BillNo, Type: xmlInt32(group.Type), ReceiverList: group.ReceiverList,
				PayerList: group.PayerList, CustomizePayerList: group.CustomizePayerList,
			},
		}}
		setMessageTopic(message, topic.MessageGroupCollection)
		return
	}
	if data.PayMessageID == "" || !strings.HasPrefix(data.NativeURL, "wxpay://c2cbizmessagehandler/hongbao/receivehongbao?") {
		return
	}
	message.Data = &messagetype.Message_RedPacket{RedPacket: &messagetype.RedPacket{
		Card: card, PayMessageID: data.PayMessageID,
		SenderC2CShowSourceURL: data.SenderC2CURL, SenderC2CShowSourceMd5: data.SenderC2CMD5,
		ReceiverC2CShowSourceURL: data.ReceiverC2CURL, ReceiverC2CShowSourceMd5: data.ReceiverC2CMD5,
		ReceiveShowSourceURL: data.ReceiveURL, ReceiveShowSourceMd5: data.ReceiveMD5,
		DetailShowSourceURL: data.DetailURL, DetailShowSourceMd5: data.DetailMD5,
		CorpName: data.CorpName, CoverInfo: data.CoverInfo,
	}}
	setMessageTopic(message, topic.MessageRedPacket)
}

// xmlInt32 读取可选整数字段，缺失或越界时不填充推测值
func xmlInt32(value string) int32 {
	number, err := strconv.ParseInt(strings.TrimSpace(value), 10, 32)
	if err != nil {
		return 0
	}
	return int32(number)
}

// xmlTimestamp 读取 XML 中明确的秒级时间，不补造服务器时间
func xmlTimestamp(value string) *timestamppb.Timestamp {
	seconds, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return nil
	}
	timestamp := timestamppb.New(time.Unix(seconds, 0))
	if timestamp.CheckValid() != nil {
		return nil
	}
	return timestamp
}

// appMessageXML 保存应用消息中可确认的公共字段
type appMessageXML struct {
	AppID       string           `xml:"appid,attr"`     // 应用 ID
	Type        string           `xml:"type"`           // 应用子类型
	Title       string           `xml:"title"`          // 卡片标题
	Description string           `xml:"des"`            // 卡片描述
	URL         string           `xml:"url"`            // 卡片地址
	ThumbURL    string           `xml:"thumburl"`       // 卡片缩略图地址
	MD5         string           `xml:"md5"`            // 附件摘要
	DataURL     string           `xml:"dataurl"`        // 音乐数据地址
	AlbumURL    string           `xml:"songalbumurl"`   // 音乐专辑封面
	Lyric       string           `xml:"songlyric"`      // 音乐歌词
	Attach      appAttachmentXML `xml:"appattach"`      // 附件字段
	WeApp       weAppInfoXML     `xml:"weappinfo"`      // 小程序字段
	MusicShare  musicShareXML    `xml:"musicShareItem"` // 音乐扩展字段
	Refer       *referMessageXML `xml:"refermsg"`       // 引用消息字段
	RecordItem  recordXMLContent `xml:"recorditem"`     // 合并记录或笔记内容
	Finder      *finderXML       `xml:"finderFeed"`     // 视频号卡片信息
	Payment     *paymentXML      `xml:"wcpayinfo"`      // 已知支付卡片信息
}

// appAttachmentXML 保存应用附件中明确出现的资源信息
type appAttachmentXML struct {
	Size           string `xml:"totallen"`     // 文件大小
	FileID         string `xml:"cdnattachurl"` // CDN 文件标识
	AESKey         string `xml:"aeskey"`       // 文件密钥
	FileExt        string `xml:"fileext"`      // 文件扩展名
	EncryptVersion string `xml:"encryver"`     // 加密版本
}

// weAppInfoXML 保存小程序身份信息
type weAppInfoXML struct {
	Username       string                   `xml:"username"`                 // 小程序用户名
	AppID          string                   `xml:"appid"`                    // 小程序 ID
	AppServiceType int32                    `xml:"appservicetype"`           // 小程序服务类型
	Type           int32                    `xml:"type"`                     // 卡片中提供的服务类型
	SecurityFlag   int32                    `xml:"secflagforsinglepagemode"` // 单页模式安全标志
	VideoPage      *miniProgramVideoPageXML `xml:"videopageinfo"`            // 视频页信息
}

// musicShareXML 保存音乐分享卡片扩展信息
type musicShareXML struct {
	CoverURL string `xml:"mvCoverUrl"`   // 音乐封面
	Artist   string `xml:"mvSingerName"` // 歌手
	MID      string `xml:"mid"`          // 音乐 ID
}

// referMessageXML 保存应用卡片中的被引用消息
type referMessageXML struct {
	Type        string                 `xml:"type"`        // 被引用消息类型
	ServerID    string                 `xml:"svrid"`       // 被引用消息服务端 ID
	FromUser    string                 `xml:"fromusr"`     // 被引用消息会话账号
	ChatUser    string                 `xml:"chatusr"`     // 被引用消息发送者
	DisplayName string                 `xml:"displayname"` // 被引用消息显示名称
	Content     referMessageContentXML `xml:"content"`     // 被引用消息正文
	CreateTime  string                 `xml:"createtime"`  // 被引用消息创建时间
}

// referMessageContentXML 同时保留文本、CDATA 和直接嵌套的消息 XML
type referMessageContentXML struct {
	Inner string `xml:",innerxml"` // 嵌套节点原文
	Text  string `xml:",chardata"` // 转义文本或 CDATA
}

// value 返回引用消息正文中的 XML 或普通文本
func (content referMessageContentXML) value() string {
	if strings.Contains(content.Inner, "<![CDATA[") {
		return content.Text
	}
	if strings.HasPrefix(strings.TrimSpace(content.Inner), "<") {
		return content.Inner
	}
	return content.Text
}

// systemMessageXML 保存具有明确标记的系统通知
type systemMessageXML struct {
	Revoke *revokeMessageXML `xml:"revokemsg"` // 撤回通知
	Pat    *patMessageXML    `xml:"pat"`       // 拍一拍通知
}

// revokeMessageXML 保存撤回通知中的目标会话与消息 ID
type revokeMessageXML struct {
	Conversation string `xml:"session"`  // 原消息会话
	MessageID    string `xml:"msgid"`    // 旧消息 ID
	NewMessageID string `xml:"newmsgid"` // 服务端新消息 ID
}

// patMessageXML 保存拍一拍通知中的会话和双方身份
type patMessageXML struct {
	Chatroom string `xml:"chatusername"`   // 拍一拍会话
	From     string `xml:"fromusername"`   // 发起者
	To       string `xml:"pattedusername"` // 被拍者
}

// recordXMLContent 保留记录 XML 的原始内层，兼容 CDATA 和嵌套节点
type recordXMLContent struct {
	Inner string `xml:",innerxml"` // 记录 XML 原文
	Text  string `xml:",chardata"` // CDATA 中解码后的记录 XML
}

// recordInfoXML 保存合并记录或笔记中已确认的结构化内容
type recordInfoXML struct {
	Title       string          `xml:"title"`                             // 记录标题
	Description string          `xml:"desc"`                              // 记录摘要
	FromScene   string          `xml:"fromscene"`                         // 来源场景
	IsChatRoom  string          `xml:"isChatRoom"`                        // 是否群聊
	Items       []recordItemXML `xml:"datalist>dataitem" validate:"dive"` // 记录条目
	EditTime    string          `xml:"edittime"`                          // 编辑时间
	EditUser    string          `xml:"editusr"`                           // 编辑者用户名
	NoteInfo    struct {
		Author string `xml:"noteauthor"` // 作者
		Editor string `xml:"noteeditor"` // 编辑者
	} `xml:"noteinfo"` // 笔记作者信息
}

// recordItemXML 保存单条记录中的公开来源字段
type recordItemXML struct {
	recordMediaXML                    // 条目中平铺的媒体资源
	DataType       string             `xml:"datatype,attr"`     // 记录条目类型
	DataID         string             `xml:"dataid,attr"`       // 条目标识
	DataSourceID   string             `xml:"datasourceid,attr"` // 来源条目标识
	HTMLID         string             `xml:"htmlid,attr"`       // HTML 引用标识
	Title          string             `xml:"datatitle"`         // 条目标题
	Description    string             `xml:"datadesc"`          // 条目正文
	Sender         string             `xml:"fromusr"`           // 发送者用户名
	SourceName     string             `xml:"sourcename"`        // 发送者显示名
	SourceHeadURL  string             `xml:"sourceheadurl"`     // 发送者头像地址
	SourceTime     string             `xml:"sourcetime"`        // 来源时间原文
	CreateTime     string             `xml:"srcMsgCreateTime"`  // 来源消息时间戳
	LocalID        string             `xml:"srcMsgLocalid"`     // 来源本地消息 ID
	NewMessageID   string             `xml:"fromnewmsgid"`      // 来源服务端消息 ID
	MessageUUID    string             `xml:"messageuuid"`       // 来源消息 UUID
	Source         *recordSourceXML   `xml:"dataitemsource"`    // 来源会话信息
	Inner          string             `xml:",innerxml"`         // 条目原文
	Location       *recordPositionXML `xml:"locitem"`           // 位置条目
	Emoji          *recordEmojiXML    `xml:"emojiitem"`         // 表情条目
}

// recordSourceXML 保存记录条目的明确会话标识
type recordSourceXML struct {
	FromUser     string `xml:"fromusr"`      // 来源用户名
	RealChatName string `xml:"realchatname"` // 来源群用户名
	HashUsername string `xml:"hashusername"` // 来源身份摘要
}

// recordMediaXML 保存记录中出现的媒体字段
type recordMediaXML struct {
	FileID          string  `xml:"cdndataurl"`                                           // 媒体资源标识
	AESKey          string  `xml:"cdndatakey"`                                           // 媒体资源密钥
	MD5             string  `xml:"fullmd5"`                                              // 媒体摘要
	Head256MD5      string  `xml:"head256md5"`                                           // 媒体头部摘要
	Size            string  `xml:"datasize"`                                             // 媒体大小
	Format          string  `xml:"datafmt"`                                              // 媒体格式
	FileType        string  `xml:"filetype"`                                             // Core 媒体类型
	EncryptVersion  string  `xml:"cdnencryver"`                                          // 加密版本
	Duration        float64 `xml:"duration" validate:"gte=0,lte=1.7976931348623157e308"` // 视频时长，秒
	ThumbID         string  `xml:"cdnthumburl"`                                          // 缩略图资源标识
	ThumbKey        string  `xml:"cdnthumbkey"`                                          // 缩略图密钥
	ThumbSize       string  `xml:"thumbsize"`                                            // 缩略图大小
	ThumbMD5        string  `xml:"thumbfullmd5"`                                         // 缩略图摘要
	ThumbHead256MD5 string  `xml:"thumbhead256md5"`                                      // 缩略图头部摘要
	Width           string  `xml:"thumbwidth"`                                           // 缩略图宽度
	Height          string  `xml:"thumbheight"`                                          // 缩略图高度
}

// recordPositionXML 保存记录条目中的位置元素
type recordPositionXML struct {
	Label       string  `xml:"label"`                           // 地点标签
	Longitude   float32 `xml:"lng" validate:"gte=-180,lte=180"` // 经度
	Latitude    float32 `xml:"lat" validate:"gte=-90,lte=90"`   // 纬度
	Name        string  `xml:"poiname"`                         // 地点名称
	POIID       string  `xml:"poiid"`                           // POI 标识
	Scale       int32   `xml:"scale" validate:"gte=0"`          // 缩放级别
	FromPOIList bool    `xml:"isFromPoiList"`                   // 是否来自 POI 列表
}

// recordEmojiXML 保存记录中的表情元素，与普通消息的属性格式分别读取
type recordEmojiXML struct {
	MD5            string `xml:"md5"`                               // 表情摘要
	URL            string `xml:"cdnurlstring"`                      // 普通资源地址
	AESKey         string `xml:"aeskey"`                            // 资源密钥
	EncryptURL     string `xml:"encrypturlstring"`                  // 加密资源地址
	ExternURL      string `xml:"externurl"`                         // 外部资源地址
	ExternMD5      string `xml:"externmd5"`                         // 外部资源摘要
	Type           int32  `xml:"uiemoticontype" validate:"gte=0"`   // 表情类型
	GameType       int32  `xml:"uigametype" validate:"gte=0"`       // 游戏类型
	GameContent    int32  `xml:"uigamecontent" validate:"gte=0"`    // 游戏内容类型
	ShowRewardTips int32  `xml:"showrewardtips" validate:"gte=0"`   // 奖励提示标志
	Width          int32  `xml:"uiemoticonwidth" validate:"gte=0"`  // 表情宽度
	Height         int32  `xml:"uiemoticonheight" validate:"gte=0"` // 表情高度
}

// miniProgramVideoPageXML 保存小程序视频页信息
type miniProgramVideoPageXML struct {
	ThumbWidth  int32 `xml:"thumbwidth" validate:"gte=0"`  // 缩略图宽度
	ThumbHeight int32 `xml:"thumbheight" validate:"gte=0"` // 缩略图高度
	FromOpenSDK bool  `xml:"fromopensdk"`                  // 是否来自 OpenSDK
}

// finderXML 保存视频号卡片中的公开信息
type finderXML struct {
	ObjectID           string           `xml:"objectId"`                        // 内容 ID
	ObjectNonceID      string           `xml:"objectNonceId"`                   // 内容随机 ID
	FeedType           string           `xml:"feedType"`                        // 内容类型
	Nickname           string           `xml:"nickname"`                        // 视频号昵称
	Avatar             string           `xml:"avatar"`                          // 视频号头像
	Description        string           `xml:"desc"`                            // 内容描述
	MediaCount         string           `xml:"mediaCount"`                      // 媒体数量
	LiveID             string           `xml:"liveId"`                          // 直播 ID
	Username           string           `xml:"username"`                        // 视频号用户名
	AuthIconURL        string           `xml:"authIconUrl"`                     // 认证图标地址
	AuthIconType       string           `xml:"authIconType"`                    // 认证图标类型
	ContactJumpInfo    string           `xml:"contactJumpInfoStr"`              // 联系人跳转信息
	SourceCommentScene string           `xml:"sourceCommentScene"`              // 评论来源场景
	Media              []finderMediaXML `xml:"mediaList>media" validate:"dive"` // 视频号媒体列表
	BizUsername        string           `xml:"bizUsername"`                     // 公众号用户名
	BizNickname        string           `xml:"bizNickname"`                     // 公众号昵称
	BizAvatar          string           `xml:"bizAvatar"`                       // 公众号头像
	BizUsernameV2      string           `xml:"bizUsernameV2"`                   // 公众号用户名
	BizAuthIconURL     string           `xml:"bizAuthIconUrl"`                  // 公众号认证图标
	BizAuthIconType    string           `xml:"bizAuthIconType"`                 // 公众号认证图标类型
	EcSource           string           `xml:"ecSource"`                        // 电商来源
	ShareBypassData    string           `xml:"finderShareExtInfo"`              // 分享扩展信息
	ForwardSource      string           `xml:"finderForwardSource"`             // 转发来源
	IsDebug            bool             `xml:"isDebug"`                         // 是否调试内容
	ContentType        string           `xml:"content_type"`                    // 内容格式
	Title              string           `xml:"title"`                           // 标题
	URL                string           `xml:"url"`                             // 内容地址
}

// finderMediaXML 保存视频号单条媒体信息
type finderMediaXML struct {
	ThumbURL          string  `xml:"thumbUrl"`                                                      // 缩略图地址
	FullCoverURL      string  `xml:"fullCoverUrl"`                                                  // 完整封面地址
	VideoPlayDuration float64 `xml:"videoPlayDuration" validate:"gte=0,lte=1.7976931348623157e308"` // 视频时长
	URL               string  `xml:"url"`                                                           // 媒体地址
	CoverURL          string  `xml:"coverUrl"`                                                      // 封面地址
	Height            int32   `xml:"height" validate:"gte=0"`                                       // 媒体高度
	MediaType         int32   `xml:"mediaType"`                                                     // 媒体类型
	FullClipInset     string  `xml:"fullClipInset"`                                                 // 完整片段内嵌信息
	Width             int32   `xml:"width" validate:"gte=0"`                                        // 媒体宽度
}

// paymentXML 保存红包或群收款卡片中明确出现的支付字段
type paymentXML struct {
	ToUsername          string              `xml:"tousername"`               // 支付方用户名
	TransactionID       string              `xml:"transcationid"`            // 交易 ID，保留协议字段拼写
	TransferID          string              `xml:"transferid"`               // 转账 ID
	TemplateID          string              `xml:"templateid"`               // 模板 ID
	URL                 string              `xml:"url"`                      // 页面地址
	IconURL             string              `xml:"iconurl"`                  // 图标地址
	ReceiverTitle       string              `xml:"receivertitle"`            // 接收方标题
	SenderTitle         string              `xml:"sendertitle"`              // 发送方标题
	SceneText           string              `xml:"scenetext"`                // 场景说明
	SenderDescription   string              `xml:"senderdes"`                // 发送方说明
	ReceiverDescription string              `xml:"receiverdes"`              // 接收方说明
	NativeURL           string              `xml:"nativeurl"`                // 原始支付地址
	SceneID             string              `xml:"sceneid"`                  // 场景 ID
	InnerType           string              `xml:"innertype"`                // 内部类型
	PayMessageID        string              `xml:"paymsgid"`                 // 支付消息 ID
	InvalidTime         string              `xml:"invalidtime"`              // 失效时间
	LocalLogoIcon       string              `xml:"locallogoicon"`            // 本地图标名称
	SenderC2CURL        string              `xml:"senderc2cshowsourceurl"`   // 发送方单聊展示素材
	SenderC2CMD5        string              `xml:"senderc2cshowsourcemd5"`   // 发送方单聊素材摘要
	ReceiverC2CURL      string              `xml:"receiverc2cshowsourceurl"` // 接收方单聊展示素材
	ReceiverC2CMD5      string              `xml:"receiverc2cshowsourcemd5"` // 接收方单聊素材摘要
	ReceiveURL          string              `xml:"recshowsourceurl"`         // 领取页展示素材
	ReceiveMD5          string              `xml:"recshowsourcemd5"`         // 领取页素材摘要
	DetailURL           string              `xml:"detailshowsourceurl"`      // 详情页展示素材
	DetailMD5           string              `xml:"detailshowsourcemd5"`      // 详情页素材摘要
	CorpName            string              `xml:"corpname"`                 // 企业名称
	CoverInfo           string              `xml:"coverinfo"`                // 封面信息
	Group               *groupCollectionXML `xml:"newaa"`                    // 群收款明细
}

// groupCollectionXML 保存群收款明细中的明确字段
type groupCollectionXML struct {
	BillNo             string `xml:"billno"`              // 账单号
	Type               string `xml:"newaatype"`           // 收款类型
	ReceiverList       string `xml:"receiverlist"`        // 接收方列表
	PayerList          string `xml:"payerlist"`           // 付款方列表
	CustomizePayerList string `xml:"customize_payerlist"` // 自定义付款方列表
}

// parseRevokeMessageID 优先读取精确的新消息 ID，缺少时回退旧 ID
func parseRevokeMessageID(input *revokeMessageXML) (uint64, error) {
	for _, value := range []string{input.NewMessageID, input.MessageID} {
		if strings.TrimSpace(value) == "" {
			continue
		}
		return strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	}
	return 0, errors.New("撤回通知缺少消息 ID")
}

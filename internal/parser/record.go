package parser

import (
	"encoding/xml"
	"strconv"
	"strings"

	messagebusiness "github.com/golemwx/sdk/business/message"
	messagetype "github.com/golemwx/sdk/types/message"
)

// appRecord 解析合并记录的内层 XML，保留条目顺序及原消息标识
func appRecord(app appMessageXML) *messagetype.Record {
	info := decodeRecordInfo(app.RecordItem)
	return &messagetype.Record{
		Title:       firstXMLString(info.Title, app.Title),
		Description: firstXMLString(info.Description, app.Description),
		FromScene:   xmlInt32(info.FromScene), IsChatRoom: info.IsChatRoom == "1",
		Items: recordItems(info.Items),
	}
}

// appNote 提取笔记作者、编辑信息、主文档和条目
func appNote(app appMessageXML) *messagetype.Note {
	info := decodeRecordInfo(app.RecordItem)
	note := &messagetype.Note{
		Title:       firstXMLString(info.Title, app.Title),
		Description: firstXMLString(info.Description, app.Description),
		Author:      info.NoteInfo.Author, Editor: firstXMLString(info.EditUser, info.NoteInfo.Editor),
		EditTime: xmlTimestamp(info.EditTime),
	}
	for _, item := range recordItems(info.Items) {
		if item.GetHTMLID() == "WeNoteHtmlFile" {
			note.HTML = item.GetMessage().GetFile().GetMedia()
			continue
		}
		note.Items = append(note.Items, item)
	}
	return note
}

// decodeRecordInfo 同时读取 recorditem 的 CDATA 原文和直接嵌套的 recordinfo
func decodeRecordInfo(content recordXMLContent) recordInfoXML {
	raw := strings.TrimSpace(firstXMLString(content.Text, content.Inner))
	if root, err := validateMessageXML(raw); err != nil || root != "recordinfo" {
		return recordInfoXML{}
	}
	var info recordInfoXML
	if xml.Unmarshal([]byte(raw), &info) != nil || messageXMLValidator.Struct(&info) != nil {
		return recordInfoXML{}
	}
	return info
}

// recordItems 转换记录中已知的来源资料和具体消息内容
func recordItems(inputs []recordItemXML) []*messagetype.RecordItem {
	items := make([]*messagetype.RecordItem, 0, len(inputs))
	for _, input := range inputs {
		id, err := strconv.ParseUint(strings.TrimSpace(input.NewMessageID), 10, 64)
		if err != nil {
			id = 0
		}
		item := &messagetype.RecordItem{
			CreateTime: xmlTimestamp(input.CreateTime), DataID: input.DataID,
			DataSourceID: input.DataSourceID, Datatype: xmlInt32(input.DataType),
			Description: input.Description, HTMLID: input.HTMLID, LocalID: xmlInt64(input.LocalID),
			MessageUUID: input.MessageUUID, NewMsgID: id, Sender: input.Sender,
			SourceHeadURL: input.SourceHeadURL, SourceName: input.SourceName,
			SourceTime: input.SourceTime, Title: input.Title,
		}
		if input.Source != nil {
			item.Source = &messagetype.RecordSource{
				FromUser: input.Source.FromUser, RealChatName: input.Source.RealChatName,
				HashUsername: input.Source.HashUsername,
			}
			item.Sender = firstXMLString(input.Sender, input.Source.FromUser)
		}
		item.Message = recordMessage(input, item)
		items = append(items, item)
	}
	return items
}

// recordMessage 按记录条目类型填充正文或媒体，不把记录代号当作普通消息代号
func recordMessage(input recordItemXML, item *messagetype.RecordItem) *messagetype.Message {
	message := &messagetype.Message{
		ID: item.GetNewMsgID(), Content: firstXMLString(input.Description, input.Title),
		Raw: input.Inner, Timestamp: item.GetCreateTime(),
	}
	switch item.GetDatatype() {
	case 1:
		setMessageType(message, &messagebusiness.TypeText)
		message.Data = &messagetype.Message_Text{Text: &messagetype.Text{Content: message.GetContent()}}
	case 2:
		media, thumb := input.recordMediaXML.media()
		setMessageType(message, &messagebusiness.TypeImage)
		message.Data = &messagetype.Message_Image{Image: &messagetype.Image{Media: media, Thumb: thumb}}
	case 4:
		media, thumb := input.recordMediaXML.media()
		setMessageType(message, &messagebusiness.TypeVideo)
		message.Data = &messagetype.Message_Video{Video: &messagetype.Video{
			Media: media, Thumb: thumb, Duration: input.Duration,
		}}
	case 6:
		setMessageType(message, &messagebusiness.TypeLocation)
		if input.Location != nil {
			message.Data = &messagetype.Message_Position{Position: &messagetype.Position{
				Label: input.Location.Label, Lon: input.Location.Longitude, Lat: input.Location.Latitude,
				Name: input.Location.Name, PoiID: input.Location.POIID,
				Scale: input.Location.Scale, FromPoiList: input.Location.FromPOIList,
			}}
		}
	case 8:
		media, _ := input.recordMediaXML.media()
		setMessageType(message, &messagebusiness.TypeFile)
		message.Data = &messagetype.Message_File{File: &messagetype.File{
			Name: optionalXMLString(input.Title), Media: media,
		}}
	case 37:
		setMessageType(message, &messagebusiness.TypeEmoji)
		if emoji := input.Emoji; emoji != nil {
			message.Data = &messagetype.Message_Emoji{Emoji: &messagetype.Emoji{
				Media:      &messagetype.Media{FileID: emoji.URL, AesKey: emoji.AESKey, MD5: emoji.MD5},
				EncryptURL: emoji.EncryptURL, ExternURL: emoji.ExternURL, ExternMD5: emoji.ExternMD5,
				Type: emoji.Type, GameType: emoji.GameType, GameContent: emoji.GameContent,
				ShowRewardTips: emoji.ShowRewardTips, Width: emoji.Width, Height: emoji.Height,
			}}
		}
	}
	formatMessageContent(message)
	return message
}

// media 提取记录条目中的正文和独立缩略图资源
func (input recordMediaXML) media() (*messagetype.Media, *messagetype.Media) {
	media := &messagetype.Media{
		FileID: input.FileID, AesKey: input.AESKey, MD5: input.MD5,
		Head256MD5: input.Head256MD5, Size: max(xmlInt64(input.Size), 0), Format: input.Format,
		FileType: xmlInt32(input.FileType), EncryptVersion: xmlInt32(input.EncryptVersion),
	}
	if input.ThumbID == "" && input.ThumbKey == "" && input.ThumbSize == "" {
		return media, nil
	}
	return media, &messagetype.Media{
		FileID: input.ThumbID, AesKey: input.ThumbKey, Size: max(xmlInt64(input.ThumbSize), 0),
		MD5: input.ThumbMD5, Head256MD5: input.ThumbHead256MD5,
		Width: xmlInt32(input.Width), Height: xmlInt32(input.Height),
	}
}

// xmlInt64 读取记录中的可选整数，缺失或越界时不填充推测值
func xmlInt64(value string) int64 {
	number, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return 0
	}
	return number
}

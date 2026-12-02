package parser

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	messagebusiness "github.com/golemwx/sdk/business/message"
	messagetype "github.com/golemwx/sdk/types/message"
)

// formatMessageContent 用已解析载荷生成可读摘要，文本正文和 Raw 保持原意
func formatMessageContent(message *messagetype.Message) {
	if message.GetType().GetCode() == messagebusiness.TypeQuote.Code {
		if strings.HasPrefix(strings.TrimSpace(message.GetContent()), "<") {
			message.Content = "[引用消息]"
		}
		if quote := message.GetQuote(); quote != nil {
			message.Content = fmt.Sprintf("%s [引用 #%d]", message.GetContent(), quote.GetID())
		}
		return
	}

	switch data := message.GetData().(type) {
	case *messagetype.Message_Text:
		message.Content = data.Text.GetContent()
	case *messagetype.Message_Image:
		if media := data.Image.GetMedia(); media != nil {
			message.Content = fmt.Sprintf("[%d x %d] %s", media.GetWidth(), media.GetHeight(), formatMediaSize(media))
		}
	case *messagetype.Message_Voice:
		voice := data.Voice
		if voice.GetMedia() != nil {
			message.Content = fmt.Sprintf("[%gs] %s", float64(voice.GetDuration())/1000, formatMediaSize(voice.GetMedia()))
			if voice.GetContent() != "" {
				message.Content += " " + voice.GetContent()
			}
		}
	case *messagetype.Message_Video:
		if video := data.Video; video.GetMedia() != nil {
			message.Content = fmt.Sprintf("[%gs] %s", video.GetDuration(), formatMediaSize(video.GetMedia()))
		}
	case *messagetype.Message_Emoji:
		if emoji := data.Emoji; emoji.GetMedia() != nil {
			message.Content = firstXMLString(emoji.GetDesc(), emoji.GetMedia().GetMD5(), "[表情]")
		}
	case *messagetype.Message_Position:
		position := data.Position
		message.Content = fmt.Sprintf("%s (%g, %g)",
			firstXMLString(position.GetName(), position.GetLabel(), "[位置]"), position.GetLat(), position.GetLon())
	case *messagetype.Message_NameCard:
		card := data.NameCard
		message.Content = firstXMLString(card.GetNickname(), card.GetUsername(), "[名片]")
		if identifier := firstXMLString(card.GetAlias(), card.GetUsername()); identifier != "" && identifier != message.GetContent() {
			message.Content += " (" + identifier + ")"
		}
	case *messagetype.Message_File:
		file := data.File
		message.Content = firstXMLString(file.GetName(), file.GetURL(), "[文件]")
		if file.GetMedia() != nil {
			message.Content += " " + formatMediaSize(file.GetMedia())
		}
	case *messagetype.Message_Link:
		link := data.Link
		message.Content = firstXMLString(link.GetTitle(), link.GetDesc(), link.GetURL(), "[链接]")
		if link.GetURL() != "" && link.GetURL() != message.GetContent() {
			message.Content += " (" + link.GetURL() + ")"
		}
	case *messagetype.Message_Record:
		record := data.Record
		message.Content = fmt.Sprintf("%s (%d 条)", firstXMLString(record.GetTitle(), record.GetDescription(), "[聊天记录]"), len(record.GetItems()))
	case *messagetype.Message_Note:
		note := data.Note
		message.Content = fmt.Sprintf("%s (%d 条)", firstXMLString(note.GetTitle(), note.GetDescription(), "[笔记]"), len(note.GetItems()))
	case *messagetype.Message_MiniProgram:
		mini := data.MiniProgram
		message.Content = firstXMLString(mini.GetTitle(), mini.GetDescription(), mini.GetURL(), "[小程序]")
	case *messagetype.Message_Finder:
		finder := data.Finder
		message.Content = firstXMLString(finder.GetDescription(), finder.GetTitle(), finder.GetNickname(), "[视频号]")
	case *messagetype.Message_Music:
		music := data.Music
		message.Content = firstXMLString(music.GetTitle(), music.GetDescription(), "[音乐]")
		if music.GetArtist() != "" {
			message.Content += " - " + music.GetArtist()
		}
	case *messagetype.Message_RedPacket:
		card := data.RedPacket.GetCard()
		message.Content = firstXMLString(card.GetSenderDescription(), card.GetTitle(), card.GetDescription(), "[红包]")
	case *messagetype.Message_Transfer:
		message.Content = firstXMLString(data.Transfer.GetTitle(), data.Transfer.GetDescription(), "[转账]")
	case *messagetype.Message_GroupCollection:
		message.Content = firstXMLString(data.GroupCollection.GetCard().GetTitle(), "[群收款]")
	case *messagetype.Message_AppCard:
		if message.GetContent() == message.GetRaw() || strings.HasPrefix(strings.TrimSpace(message.GetContent()), "<") {
			message.Content = fmt.Sprintf("[应用消息 type=%d]", data.AppCard.GetType())
		}
	case *messagetype.Message_System:
		if revoke := data.System.GetRevoke(); revoke != nil {
			message.Content = fmt.Sprintf("撤回消息 #%d", revoke.GetMessageID())
		} else {
			message.Content = readableMessageContent(message.GetContent(), "[系统消息]")
		}
	case *messagetype.Message_Pat:
		message.Content = fmt.Sprintf("%s 拍了拍 %s", data.Pat.GetFrom(), data.Pat.GetTo())
	default:
		fallback := "[" + message.GetType().GetDesc() + "]"
		if message.GetType().GetDesc() == "" {
			fallback = fmt.Sprintf("[消息 type=%d]", message.GetType().GetCode())
		}
		message.Content = readableMessageContent(message.GetContent(), fallback)
	}
}

// formatMediaSize 使用原文确认的字节数生成适合日志的大小
func formatMediaSize(media *messagetype.Media) string {
	const base = 1000
	units := [...]string{"B", "kB", "MB", "GB", "TB", "PB", "EB"}
	size := max(media.GetSize(), 0)
	if size < base {
		return strconv.FormatInt(size, 10) + " B"
	}

	value, unit := float64(size), 0
	for value >= base && unit < len(units)-1 {
		value /= base
		unit++
	}
	formatted := strconv.FormatFloat(value, 'f', 1, 64)
	formatted = strings.TrimSuffix(formatted, ".0")
	return formatted + " " + units[unit]
}

// readableMessageContent 提取系统或未知 XML 的可读文本，不把节点和属性当作日志摘要
func readableMessageContent(content, fallback string) string {
	if !strings.HasPrefix(strings.TrimSpace(content), "<") {
		return content
	}
	if _, err := validateMessageXML(content); err != nil {
		return fallback
	}
	decoder := xml.NewDecoder(strings.NewReader(content))
	var result strings.Builder
	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		if text, ok := token.(xml.CharData); ok {
			value := strings.TrimSpace(string(text))
			if value != "" {
				if result.Len() != 0 {
					result.WriteByte(' ')
				}
				result.WriteString(value)
			}
		}
	}
	return firstXMLString(result.String(), fallback)
}

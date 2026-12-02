package parser

import (
	"testing"

	"github.com/golemwx/frame/internal/coreport"
)

// TestHandleMessageParsesRecordItems 验证 CDATA 与嵌套记录包含实际条目及其消息载荷
func TestHandleMessageParsesRecordItems(t *testing.T) {
	record := `<recordinfo><title>会话记录</title><desc>记录摘要</desc><fromscene>2</fromscene><isChatRoom>1</isChatRoom>` +
		`<datalist count="2"><dataitem datatype="1" dataid="text-id"><datadesc>原文</datadesc>` +
		`<fromnewmsgid>9007199254740993</fromnewmsgid><srcMsgCreateTime>1700000000</srcMsgCreateTime>` +
		`<dataitemsource><fromusr>alice</fromusr><realchatname>room@chatroom</realchatname></dataitemsource></dataitem>` +
		`<dataitem datatype="2" dataid="image-id"><cdndataurl>image</cdndataurl><cdndatakey>image-key</cdndatakey>` +
		`<datasize>120</datasize><fullmd5>image-md5</fullmd5><cdnthumburl>thumb</cdnthumburl><cdnthumbkey>thumb-key</cdnthumbkey>` +
		`<thumbsize>20</thumbsize><thumbwidth>80</thumbwidth></dataitem></datalist></recordinfo>`
	for _, testCase := range []struct {
		name  string // 场景名称
		inner string // 记录节点内容
	}{
		{name: "CDATA 记录", inner: "<![CDATA[" + record + "]]>"},
		{name: "嵌套记录", inner: record},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			xml := `<appmsg><type>19</type><title>外层标题</title><recorditem>` + testCase.inner + `</recorditem></appmsg>`
			message := parseContentTestMessage(t, coreport.IncomingMessage{Type: 49, Content: xml})
			got := message.GetRecord()
			if got.GetTitle() != "会话记录" || got.GetDescription() != "记录摘要" || got.GetFromScene() != 2 ||
				!got.GetIsChatRoom() || len(got.GetItems()) != 2 {
				t.Fatalf("聊天记录标题或条目错误: %v", got)
			}
			text, image := got.GetItems()[0], got.GetItems()[1]
			if text.GetNewMsgID() != 9007199254740993 || text.GetSender() != "alice" ||
				text.GetCreateTime().GetSeconds() != 1700000000 || text.GetMessage().GetText().GetContent() != "原文" ||
				text.GetSource().GetRealChatName() != "room@chatroom" {
				t.Fatalf("记录文本或原消息标识错误: %v", text)
			}
			media := image.GetMessage().GetImage()
			if media.GetMedia().GetFileID() != "image" || media.GetMedia().GetAesKey() != "image-key" ||
				media.GetMedia().GetSize() != 120 || media.GetMedia().GetMD5() != "image-md5" ||
				media.GetThumb().GetFileID() != "thumb" || media.GetThumb().GetAesKey() != "thumb-key" ||
				media.GetThumb().GetWidth() != 80 {
				t.Fatalf("记录中的图片资源错误: %v", media)
			}
		})
	}
}

// TestHandleMessageParsesNoteItems 验证笔记主文档、作者和实际内容条目
func TestHandleMessageParsesNoteItems(t *testing.T) {
	xml := `<appmsg><type>24</type><recorditem><![CDATA[<recordinfo><title>笔记</title>` +
		`<noteinfo><noteauthor>author</noteauthor><noteeditor>editor</noteeditor></noteinfo><edittime>1700000000</edittime>` +
		`<datalist><dataitem datatype="8" htmlid="WeNoteHtmlFile"><cdndataurl>html</cdndataurl>` +
		`<cdndatakey>html-key</cdndatakey><datasize>30</datasize></dataitem>` +
		`<dataitem datatype="1"><datadesc>笔记正文</datadesc></dataitem></datalist></recordinfo>]]></recorditem></appmsg>`
	note := parseContentTestMessage(t, coreport.IncomingMessage{Type: 49, Content: xml}).GetNote()
	if note.GetTitle() != "笔记" || note.GetAuthor() != "author" || note.GetEditor() != "editor" ||
		note.GetEditTime().GetSeconds() != 1700000000 || note.GetHTML().GetFileID() != "html" ||
		note.GetHTML().GetAesKey() != "html-key" || len(note.GetItems()) != 1 ||
		note.GetItems()[0].GetMessage().GetText().GetContent() != "笔记正文" {
		t.Fatalf("笔记内容或主文档错误: %v", note)
	}
}

// TestHandleMessageParsesOtherRecordItems 验证记录中的视频、位置、文件、表情及未知条目
func TestHandleMessageParsesOtherRecordItems(t *testing.T) {
	xml := `<appmsg><type>19</type><recorditem><recordinfo><datalist>` +
		`<dataitem datatype="4"><cdndataurl>video</cdndataurl><duration>2.5</duration></dataitem>` +
		`<dataitem datatype="6"><locitem><lat>31.25</lat><lng>121.5</lng><poiname>广场</poiname></locitem></dataitem>` +
		`<dataitem datatype="8"><datatitle>文件</datatitle><cdndataurl>file</cdndataurl><datasize>18446744073709551615</datasize></dataitem>` +
		`<dataitem datatype="37"><emojiitem><md5>emoji-md5</md5><cdnurlstring>emoji</cdnurlstring><uiemoticonwidth>80</uiemoticonwidth></emojiitem></dataitem>` +
		`<dataitem datatype="99"><datadesc>未知内容</datadesc><fromnewmsgid>18446744073709551615</fromnewmsgid></dataitem>` +
		`<dataitem datatype="1"><fromnewmsgid>18446744073709551616</fromnewmsgid></dataitem>` +
		`</datalist></recordinfo></recorditem></appmsg>`
	items := parseContentTestMessage(t, coreport.IncomingMessage{Type: 49, Content: xml}).GetRecord().GetItems()
	if len(items) != 6 {
		t.Fatalf("记录条目丢失: %v", items)
	}
	if items[0].GetMessage().GetVideo().GetMedia().GetFileID() != "video" ||
		items[0].GetMessage().GetVideo().GetDuration() != 2.5 ||
		items[1].GetMessage().GetPosition().GetLon() != 121.5 ||
		items[2].GetMessage().GetFile().GetName() != "文件" || items[2].GetMessage().GetFile().GetMedia().GetSize() != 0 ||
		items[3].GetMessage().GetEmoji().GetMedia().GetMD5() != "emoji-md5" ||
		items[4].GetMessage().GetData() != nil || items[4].GetNewMsgID() != 18446744073709551615 ||
		items[4].GetMessage().GetRaw() == "" || items[5].GetNewMsgID() != 0 {
		t.Fatalf("记录内容或整数范围处理错误: %v", items)
	}
}

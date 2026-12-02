package parser

import (
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/sdk/topic"
)

// TestHandleMessageFormatsReadableContent 验证消息载荷生成可读摘要并保留原始输入
func TestHandleMessageFormatsReadableContent(t *testing.T) {
	tests := []struct {
		name      string // 场景名称
		code      int32  // Core 消息类型
		sender    string // Core 消息发送者
		content   string // Core 原始正文
		source    string // Core 消息来源
		want      string // 可读摘要
		wantTopic string // SDK 事件主题
	}{
		{
			name: "文本保留完整正文", code: 1, content: "第一行\n第二行", want: "第一行\n第二行",
			wantTopic: topic.MessageText,
		},
		{
			name: "图片包含尺寸及单位大小", code: 3,
			content: `<msg><img cdnmidimgurl="mid" length="1200" width="80" height="60"/></msg>`,
			want:    "[80 x 60] 1.2 kB", wantTopic: topic.MessageImage,
		},
		{
			name: "语音附识别文本", code: 34,
			content: `<voicemsg length="1200" voicelength="1500" voiceformat="0"/>`,
			want:    "[1.5s] 1.2 kB", wantTopic: topic.MessageVoice,
		},
		{
			name: "表情用描述", code: 47,
			content: `<emoji md5="digest" len="50" desc="开心"/>`,
			want:    "开心", wantTopic: topic.MessageEmoji,
		},
		{
			name: "位置用地点及坐标", code: 48,
			content: `<location x="31.25" y="121.5" poiname="广场"/>`,
			want:    "广场 (31.25, 121.5)", wantTopic: topic.MessageLocation,
		},
		{
			name: "文件用名称和大小", code: 49,
			content: `<appmsg><type>6</type><title>报告.pdf</title><appattach><totallen>1200</totallen>` +
				`<cdnattachurl>file-id</cdnattachurl></appattach></appmsg>`,
			want: "报告.pdf 1.2 kB", wantTopic: topic.MessageFileAttach,
		},
		{
			name: "链接用标题和 URL", code: 49,
			content: `<appmsg><type>5</type><title>项目文档</title><url>https://example.com</url></appmsg>`,
			want:    "项目文档 (https://example.com)", wantTopic: topic.MessageLink,
		},
		{
			name: "记录用标题和条目数", code: 49,
			content: `<appmsg><type>19</type><recorditem><recordinfo><title>会话记录</title><datalist>` +
				`<dataitem datatype="1"><datadesc>原文</datadesc></dataitem></datalist></recordinfo></recorditem></appmsg>`,
			want: "会话记录 (1 条)", wantTopic: topic.MessageRecord,
		},
		{
			name: "小程序用标题", code: 49,
			content: `<appmsg><type>33</type><title>天气查询</title><weappinfo><appid>weather</appid></weappinfo></appmsg>`,
			want:    "天气查询", wantTopic: topic.MessageMiniProgram,
		},
		{
			name: "视频号用描述", code: 49,
			content: `<appmsg><type>51</type><finderFeed><desc>一段视频</desc></finderFeed></appmsg>`,
			want:    "一段视频", wantTopic: topic.MessageFinder,
		},
		{
			name: "音乐用标题和歌手", code: 49,
			content: `<appmsg><type>76</type><title>晴天</title><musicShareItem><mvSingerName>周杰伦</mvSingerName>` +
				`</musicShareItem></appmsg>`,
			want: "晴天 - 周杰伦", wantTopic: topic.MessageMusic,
		},
		{
			name: "无法细分的应用卡片使用类型占位", code: 49,
			content: `<appmsg><type>91</type><title>未知卡片</title></appmsg>`,
			want:    "未知卡片", wantTopic: topic.MessageAppCard,
		},
		{
			name: "系统 XML 提取可读文本", code: 10000,
			content: `<sysmsg><content>服务器通知</content></sysmsg>`,
			want:    "服务器通知", wantTopic: topic.MessageSystem,
		},
		{
			name: "未知 XML 提取可读文本", code: 12345,
			content: `<unknown><title>状态</title><desc>等待处理</desc></unknown>`,
			want:    "状态 等待处理", wantTopic: topic.MessageAll,
		},
		{
			name: "群消息摘要保留可读正文", code: 1, sender: "room@chatroom", content: "alice:\n@所有人 会议开始",
			source: `<msgsource><atuserlist>all</atuserlist></msgsource>`,
			want:   "@所有人 会议开始", wantTopic: topic.MessageText,
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			message := parseContentTestMessage(t, coreport.IncomingMessage{
				Type: testCase.code, Sender: testCase.sender, Content: testCase.content, Source: testCase.source,
			})
			if message.GetContent() != testCase.want || message.GetRaw() != testCase.content ||
				message.GetType().GetTopic() != testCase.wantTopic {
				t.Fatalf("消息摘要、原文或主题错误: content=%q raw=%q message=%v", message.GetContent(), message.GetRaw(), message)
			}
		})
	}
}

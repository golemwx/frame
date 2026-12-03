package message

import (
	"bytes"
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/golemwx/frame/internal/coreport"
)

// voiceTranscriptionTimeout 与 Core 语音转写最长等待时间一致
const voiceTranscriptionTimeout = 2 * time.Minute

// DownloadVoice 下载语音原始编码，不把错误 JSON 当作语音
func (c *Client) DownloadVoice(ctx context.Context, params coreport.VoiceDownloadParams) ([]byte, error) {
	query := voiceQuery(params.ID, params.NewID, params.Size)
	var target bytes.Buffer
	if err := c.client.DownloadTo(ctx, "/api/message/download/voice", query, &target); err != nil {
		return nil, err
	}
	return target.Bytes(), nil
}

// TranscribeVoice 解码语音识别字符串外壳，空字符串是合法结果
func (c *Client) TranscribeVoice(ctx context.Context, params coreport.VoiceTranscribeParams) (string, error) {
	query := voiceQuery(uint64(params.ID), params.NewID, params.Size)
	query.Set("format", strconv.FormatInt(int64(params.Format), 10))
	var result string
	err := c.client.DoJSONWithTimeout(ctx, voiceTranscriptionTimeout, http.MethodGet, "/api/message/transcribe/voice", query, nil, &result)
	return result, err
}

// voiceQuery 把消息标识和正文大小编码为精确十进制
func voiceQuery(id, newID uint64, size uint32) url.Values {
	return url.Values{"id": {strconv.FormatUint(id, 10)}, "new_id": {strconv.FormatUint(newID, 10)}, "size": {strconv.FormatUint(uint64(size), 10)}}
}

package moments

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"

	"github.com/golemwx/frame/internal/coreport"
)

// Sync 获取一页同步，不在客户端保留或推进游标
func (c *Client) Sync(ctx context.Context, key []byte) (coreport.MomentsSyncResult, error) {
	query := make(url.Values)
	if len(key) != 0 {
		query.Set("key", base64.StdEncoding.EncodeToString(key))
	}
	var raw syncResponse
	err := c.client.DoJSON(ctx, http.MethodGet, "/api/moments/sync", query, nil, &raw)
	return coreport.MomentsSyncResult{Objects: raw.Objects, Operations: raw.Operations, Unknown: raw.Unknown, Key: raw.Key, HasMore: raw.HasMore}, err
}

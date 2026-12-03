package message

import "github.com/golemwx/frame/internal/coreport"

// recordItems 映射记录条目，不生成标识或重新上传资源
func recordItems(items []coreport.RecordItem) []recordItem {
	if items == nil {
		return nil
	}
	result := make([]recordItem, len(items))
	for index, item := range items {
		result[index] = recordItem{
			DataType: item.DataType, DataID: item.DataID, HTMLID: item.HTMLID, DataSourceID: item.DataSourceID,
			Title: item.Title, Description: item.Description, Sender: item.Sender, SourceName: item.SourceName,
			SourceHeadURL: item.SourceHeadURL, SourceTime: item.SourceTime, CreateTime: item.CreateTime,
			LocalID: item.LocalID, NewMessageID: item.NewMessageID, MessageUUID: item.MessageUUID,
			Source: (*recordSource)(item.Source), Media: (*recordMedia)(item.Media),
			Emoji: (*recordEmoji)(item.Emoji), Location: (*recordPosition)(item.Location),
		}
	}
	return result
}

// baseResult 保留基础响应状态，不把外壳成功当成协议成功
func baseResult(raw *coreport.BaseResponseData) coreport.OperationResult {
	result := coreport.OperationResult{BaseResponse: raw}
	if raw != nil {
		if raw.Code != nil {
			result.Code = int64(*raw.Code)
		}
		if raw.Message != nil {
			result.Message = raw.Message.Value
		}
	}
	return result
}

// textValue 读取来源 wrapper 的文字值，不修改完整原始响应
func textValue(value *coreport.StringValue) string {
	if value == nil {
		return ""
	}
	return value.Value
}

// textPointer 保留字符串 wrapper 的存在性，明确空壳投影为空字符串
func textPointer(value *coreport.StringValue) *string {
	if value == nil {
		return nil
	}
	return new(value.Value)
}

// uintID 扩宽可选原始消息标识
func uintID(value *uint32) *uint64 {
	if value == nil {
		return nil
	}
	return new(uint64(*value))
}

// uintTime 扩宽可选服务器时间，不生成本地时间
func uintTime(value *uint32) *int64 {
	if value == nil {
		return nil
	}
	return new(int64(*value))
}

// intTime 扩宽有符号时间并保留缺失
func intTime(value *int32) *int64 {
	if value == nil {
		return nil
	}
	return new(int64(*value))
}

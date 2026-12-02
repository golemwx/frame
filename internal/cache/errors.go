package cache

import "errors"

// ErrInvalidData 表示缓存写入数据缺少必要字段或内部字段不一致
var ErrInvalidData = errors.New("缓存数据无效")

// ErrInvalidKey 表示查询键或联系人选择器格式无效
var ErrInvalidKey = errors.New("缓存键无效")

// ErrNotFound 表示目标记录当前不在缓存中
var ErrNotFound = errors.New("缓存记录不存在")

// ErrLookupFailed 表示 Core 联系人详情查询或其逐项状态失败
var ErrLookupFailed = errors.New("联系人详情查询失败")

// ErrAmbiguous 表示选择器匹配到多个联系人
var ErrAmbiguous = errors.New("联系人选择器不唯一")

// ErrNotLoaded 表示所需缓存资料尚未完成加载
var ErrNotLoaded = errors.New("缓存资料尚未加载")

// ErrAccountMismatch 表示缓存绑定账号与数据文件账号不一致
var ErrAccountMismatch = errors.New("缓存账号不匹配")

// ErrFileFormat 表示缓存文件格式、结构或内容无效
var ErrFileFormat = errors.New("缓存文件格式无效")

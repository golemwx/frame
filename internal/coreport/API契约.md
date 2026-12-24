# Coreport API 契约

本文件固定实施时的名字、字段和所有权。共享包不导入 Core。接口按本文件实现，额外字段/方法先同步更新契约，避免两种 adapter 各自命名。

coreport 与接入清单中对应的 Core 参数、结果和同步 schema 一一对齐，独立声明完整的原始字段及嵌套类型，不按 SDK proto 的字段集合裁剪。下表固定已核对的字段与方法，不是允许丢弃其他来源字段的白名单；完整字段以对应 Core schema 和 [返回 DTO 字段](../../adapters/返回DTO字段.md) 为依据，F01 实施时逐项核对并补全声明。来源不同的响应保持各自结构，不能为复用一个资料结构丢掉原始字段或列表。已有扁平字段可作为明确的读取投影，原始 wrapper、Buffer 及其元数据仍须有对应声明，禁止用 any 或 Core 类型代替。

adapter 只做传输、解码、字段复制及明确的表示转换，不生成联系人业务类型、好友关系或成员角色。parser 处理同步输入的 SDK 转换；host 实现 SDK 能力时复用共享转换，执行字段裁剪、关联补全与业务规则。Core 原始字段不直接进入 SDK 公共契约。

## 状态和通知

类型放 `login.go`。`LoginStatus` 为 Frame string 类型，其带中文注释的常量为 `LoginUnknown="unknown"`、`LoginUnLoggedIn="unlogged_in"`、`LoginLoggedIn="logged_in"`、`LoginOffline="offline"`、`LoginOnline="online"`。Core 状态是中文字符串，adapter 在本域转换；未识别状态不得归 Online。LoggedIn 是认证中间态。

| 类型 | 精确字段 |
| --- | --- |
| LoginState | `Status LoginStatus`、`Account *ContactData`、`LoginAt *time.Time`、`UpdatedAt *time.Time` |
| LoginNoticeKind | Frame string 枚举：`LoginQRCode="qrcode"`、`LoginScanState="scan_state"`、`LoginVerification="verification"`、`LoginCompleted="completed"` |
| LoginScanStatus | Frame string 枚举：`ScanPending="pending"`、`ScanScanned="scanned"`、`ScanConfirmed="confirmed"`、`ScanTimeout="timeout"`、`ScanCanceled="canceled"`、`ScanDeviceVerify="device_verify"`、`ScanPINVerify="pin_verify"` |
| LoginNotice | `Kind LoginNoticeKind`、`QRCode []byte`、`QRCodeURL string`、`ScanStatus LoginScanStatus`、`VerifyURL string`、`Message string`、`Account *ContactData` |
| LoginSink | `func(context.Context, LoginNotice) error` |
| SyncSink | `func(context.Context, Event) error` |

LoginNotice 的图片为原始图片字节，URL 与图片可以只提供实际取得的一项；与当前 SDK 的 QRCode/QRCodeURL 字段同义。Kind=Completed 后 app 仍确认 Online 和账号。VerifyURL 是独立人工验证地址，不能写进 QRCodeURL；SDK 当前无 Verify 事件，app 将此提示写到专用 LoginPrompt io.Writer（入口默认 stderr），不进入 slog 或系统事件。验证通知 Message 只提供可展示原因，禁止携带密码、扫码票据、会话 key。错误由 Run 返回 coreport.Error，不额外把敏感失败对象塞进通知。

```go
type Login interface {
    Status(ctx context.Context) (LoginState, error)
    Run(ctx context.Context, sink LoginSink) error
    Logout(ctx context.Context) error
}

type SyncSource interface {
    Start(ctx context.Context, sink SyncSink) (func() error, error)
}

type Lifecycle interface {
    Start(ctx context.Context) error
    Stop() error
}
```

Embed SyncSource.Start 返回前已登记唯一回调；stop 返回 error 且可并发重复调用，cancel 先解除 sink 等待，随后注销并等回调退出。HTTP Start 先准备取消路径，后台状态检查/订阅可在 Core 不可达时等待。Lifecycle 为 Embed 独有依赖，HTTP 不注入空成功实现。

## 入站 Event

类型放 `event.go`，Parser 固定调用入口为 `Handle(ctx context.Context, event coreport.Event) error`。Frame 采用 string EventKind 枚举，其值对应 Core 已识别主题：`EventModifyUserInfo`、`EventModifyContact`、`EventDeleteContact`、`EventNewMessage`、`EventModifyUserAvatar`、`EventFunctionSwitch`、`EventUserInfoExtend`、`EventModifyChatroomMember`、`EventQuitChatroom`、`EventModifyChatroomMemberDisplayName`。每个常量用中文注释声明主题及对应字段，值沿用清单中的 `sync::...` 字符串。

| Event 精确字段 | 所属 payload |
| --- | --- |
| `Kind EventKind` | 决定唯一有效 payload |
| `Message *IncomingMessage` | EventNewMessage |
| `Contact *ContactData` | EventModifyContact |
| `DeletedContact *ContactDeletion` | EventDeleteContact |
| `User *UserData` | EventModifyUserInfo |
| `Avatar *AvatarChange` | EventModifyUserAvatar |
| `Switch *FunctionSwitch` | EventFunctionSwitch |
| `UserExtend *UserExtendData` | EventUserInfoExtend |
| `Member *MemberData` | EventModifyChatroomMember，Room 为空，不猜群归属 |
| `MemberQuit *MemberQuit` | EventQuitChatroom |
| `MemberDisplayName *MemberDisplayName` | EventModifyChatroomMemberDisplayName |

payload 不允许任意 any/Core proto。adapter 校验 kind/payload 的类型和必要身份字段，转换出的 Event 转交后不修改。Embed 不重复 clone Core 已隔离对象；SDK 跨进程另行解码。Core unknown/HTTP init 聚合不另造重复的普通业务事件。

| Payload | 精确字段 |
| --- | --- |
| IncomingMessage | `ID int32`、`NewID int64`、`Sender string`、`Receiver string`、`Type int32`、`CreateTime int64`、`Content string`、`Source string`、`PushContent string` |
| ContactDeletion | `Username string`、`Scene *uint32` |
| UserData | `Username *string`、`Nickname *string`、`Gender *int32`、`Country *string`、`Province *string`、`City *string`、`Signature *string` |
| AvatarChange | `Type *uint32`、`Data []byte`、`MD5 *string`、`BigAvatarURL *string`、`SmallAvatarURL *string`；Core 无 username，归属当前账号 |
| FunctionSwitch | `ID uint32`、`Value uint32` |
| UserExtendData | `BrandList *string`、`BigAvatarURL *string`、`SmallAvatarURL *string`、`ExtendXML *string`、`RegistryCountry *string`；Core 无 username，不把 Alias/Country 等普通用户字段猜进此通知 |
| MemberQuit | `Room string`、`Username *string` |
| MemberDisplayName | `Room string`、`Username string`、`DisplayName *string` |

原字段缺失使用 pointer；字符串 wrapper 出现但 value 空的读取投影为指向空字符串，原始外壳仍保留。各类通知按自己的 Core schema 保留字段，不将不同来源强行补成同一份业务资料；不存在的字段保持缺失。Room/Username 身份不明确的退出不能删整个群，账号和关系归属由 parser 根据已确认上下文处理。

## 资料与操作结果

`contact.go`、`chatroom.go` 中如下结构独立于 SDK，保留对应 Core 来源的原始资料与结果。parser 转 SDK 资料/事件，host 转 SDK 查询结果；详情与名单的合并不回写成伪造的 Core 响应。表中共同字段不能代替各来源完整结构的声明。

| 类型 | 精确字段 |
| --- | --- |
| ContactData | `Username string`、`ContactType *uint32`、`VerifyFlag *uint32`、`BitMask *uint32`、`BitValue *uint32`、`Nickname *string`、`Remark *string`、`Alias *string`、`Gender *int32`、`Country *string`、`Province *string`、`City *string`、`Signature *string`、`AvatarData []byte`、`BigAvatarURL *string`、`SmallAvatarURL *string`、`Chatroom *ChatroomData`；其余原始字段及嵌套结构按对应来源完整声明 |
| ChatroomData | `Owner *string`、`MemberCount *uint32`、`Announcement *string`、`Members *MemberListData` |
| MemberListData | `Count *uint32`、`Members []MemberData` |
| MemberData | `Room string`、`Username string`、`Nickname *string`、`DisplayName *string`、`Remark *string`、`Alias *string`、`Gender *int32`、`ContactType *uint32`、`VerifyFlag *uint32`、`AvatarData []byte`、`BigAvatarURL *string`、`SmallAvatarURL *string`、`InviterUsername *string`、`Country *string`、`Province *string`、`City *string`、`Signature *string`、`Flags *uint32`、`Status *uint32`、`ExtendXML *string`；各来源仅填实际字段，完整原始结构分别声明，不补派生角色或详情票据 |
| ItemResult | `Username string`、`Code int64`、`Message string` |
| OperationResult | `Code int64`、`Message string` |
| ContactItem | `Contact *ContactData`、`Result ItemResult`；仅为身份与逐项状态已确认后的读取投影，不代替原始响应 |
| ContactQueryResult | `Items []ContactItem` 读取投影；另完整保留原始 contact_count、contact_list、code、ticket、send_message_ticket_list，票据元素保留原始 username/ticket 及存在性，由 host 按 username 关联 |
| SearchContactParams | `Keyword string`、`FromScene uint32`、`SearchScene uint32` |
| SearchContactResult | `Contacts []ContactData`、`V1 string`、`V2 string`、`AntispamTicket string`、`Result OperationResult` |
| FriendRequest | `V1 string`、`V2 string`、`Content string`、`Scene uint32` |
| FriendVerification | `V1 string`、`V2 string`、`Scene uint32` |
| ContactOperationResult | `Username string`、`Result OperationResult` |
| ChatroomInfo | `Raw *RoomInfoData`、`Chatroom string`、`Announcement *string`、`InfoVersion *int32`、`AnnouncementEditor *string`、`AnnouncementPublishTime *int64`、`Status *int32`、`BusinessType *int32`、`Tools *RoomTools` |
| QRCodeResult | `Raw *QRCodeData`、`Image []byte`、`URL string`、`Style *uint32`、`FooterWording *string`、`RevokeQRCodeID *string`、`RevokeQRCodeWording *string` |
| ChatroomMembers | `Raw *RoomMembersData`、`Chatroom string`、`ServerVersion *int32`、`Count *uint32`、`Members []MemberData`、`InfoMask *uint32`、`Result OperationResult` |
| ChatroomCreateResult | `Raw *RoomCreateData`、`Chatroom string`、`Topic *string`、`Contact *ContactData`、`Members []MemberData`、`Items []ItemResult`、`MemberCount *uint32`、`BigAvatarURL *string`、`SmallAvatarURL *string`、`AvatarBuffer *BufferData`、`Result OperationResult`；Contact 只填创建响应实际确认的群资料 |
| ChatroomOperationResult | `Added *RoomAddMembersData`、`Removed *RoomRemoveMembersData`、`BaseResponse *BaseResponseData`、`Items []ItemResult`、`Result OperationResult`；邀请只填实际 `BaseResponse` |

ItemResult.Code/OperationResult.Code 是 Core 已返回业务值，不当 gRPC code。没有真实逐项返回的邀请操作保留实际 `BaseResponse` 与可确认的 `Result`，管理员操作保留其实际 `Result`，均不编造 `Items`。联系人详情的 code/资料/票据关联先按实际协议样本核对；无法确认对应关系时返回格式错误，不错配用户身份。

coreport 不声明 ContactKind、MemberRole 或对应派生字段。联系人 Type 和成员 Role 直接在共享 parser/host 转 SDK 时判断，不在 adapter 中先做一次分类。不得使用 Core 的原始数字作为 SDK 公共枚举；零值、未知标志或来源不足时使用 SDK 未指定值，不能默认 Friend/Member

SDK 联系人分类规则统一见 [parser 方案](../parser/设计方案.md#固定外部接口) 和 [联系人 host 方案](../host/contact/设计方案.md#资料字段与转换)，不作为 adapter 转换任务。当前 Core 的联系人资料只有 ContactType、VerifyFlag 等原始标志，没有与 SDK Type 对应的 ContactKind；F01 不新增同义分类

Core 的 ContactType、VerifyFlag 与 BitValue/BitMask 各自独立，adapter 原样传入 coreport 并保留出现性，不能仅留在私有 DTO 中，也不提前解释成 SDK 类型。BitValue 与 BitMask 的有效通讯录位只能证明通讯录关系，不能单独证明普通个人好友类型。共享层判定为 Chatroom 不意味着附带完整群扩展，未取得的 ChatroomData 字段保持缺失

AvatarData 统一表达 Core avatar_buffer 中实际图片 data；nil 表示未取得或 data 没有 presence，非 nil 空 slice 表示源明确提供空图片。avatar_buffer 外壳存在但 data 缺失不能当作清空；有图片 URL 也不能自动下载并填补 AvatarData。Embed 使用字段 presence，HTTP 使用实际 JSON data 字段出现性，不能仅用 GetData 或空字符串判断。Core encoding/json 的 omitempty 可能省略空 data，HTTP 只能保留实际收到的出现性，不能复原被省略的清空意图。转换 SDK Avatar.Data 时保留取得的区别，SDK Avatar 的 small/large 分别来自 SmallAvatarURL/BigAvatarURL

成员名单、详情和操作响应在 coreport 中分别保留原始资料。host 构造 SDK Member 时按已确认的 `(Room, Username)` 合并：完整名单提供昵称、DisplayName、头像 URL、InviterUsername 和原始 Flags；群成员详情的联系人资料补 Alias、AvatarData、Remark、Country、Province、City、Signature；创建/添加/移除成员响应只使用其实际出现的字段。没有这些字段的来源保留 nil，不能以本次请求替代响应。MemberDetail 仍返回 ContactQueryResult，host 必须验证 username 和本次查询的 room 上下文，不将补全资料回填为原始 MemberData

Ticket 只来自 GetContactResponse 中带 username 的好友申请有效票据；coreport 保留原始票据列表，host 按明确 username 匹配后填入 SDK Member.Ticket。不得按 ticket 数组位置错配，也不能用 send_message_ticket_list 或 SearchContactResult.AntispamTicket 代替。没有匹配票据时保持缺失，明确匹配到空 ticket 时保留空值。SDK Member 当前没有 Gender 或好友布尔字段，这只限制 SDK 输出，不作为裁剪 coreport 原始字段的依据

SDK Role 只承载共享层已确认的群内角色。当前完整名单的 flag/chatroom_member_flag 是原始成员标志，proto 和现有服务没有给出可直接套用的角色枚举；coreport 保留原值，parser/host 未确认位义时使用 SDK 未指定角色，不能默认 Member 或 Admin。相同 room 的已确认 ChatroomData.Owner 与成员 username 匹配时，host 可补 SDK Owner；管理员和普通成员必须取得可靠角色依据，ContactType/VerifyFlag 不作为群内角色证据。通用 ModifyChatroomMember 没有 Room、DisplayName 或 InviterUsername，保留这些缺失，不能将其任意写入某个群

```go
type Contact interface {
    List(ctx context.Context) ([]string, error)
    Detail(ctx context.Context, usernames []string) (ContactQueryResult, error)
    Search(ctx context.Context, params SearchContactParams) (SearchContactResult, error)
    SendRequest(ctx context.Context, params FriendRequest) (ContactOperationResult, error)
    PassVerify(ctx context.Context, params FriendVerification) (ContactOperationResult, error)
    SetRemark(ctx context.Context, username, remark string) (OperationResult, error)
    Blacklist(ctx context.Context, username string, enabled bool) (OperationResult, error)
    Delete(ctx context.Context, username string) (OperationResult, error)
}

type Chatroom interface {
    Info(ctx context.Context, room string) (ChatroomInfo, error)
    QRCode(ctx context.Context, room string) (QRCodeResult, error)
    ListMembers(ctx context.Context, room string) (ChatroomMembers, error)
    MemberDetail(ctx context.Context, room string, usernames []string) (ContactQueryResult, error)
    Create(ctx context.Context, usernames []string) (ChatroomCreateResult, error)
    AddMembers(ctx context.Context, room string, usernames []string) (ChatroomOperationResult, error)
    InviteMembers(ctx context.Context, room string, usernames []string) (ChatroomOperationResult, error)
    RemoveMembers(ctx context.Context, room string, usernames []string) (ChatroomOperationResult, error)
    AddAdmins(ctx context.Context, room string, usernames []string) (OperationResult, error)
    RemoveAdmins(ctx context.Context, room string, usernames []string) (OperationResult, error)
    TransferOwner(ctx context.Context, room, username string) (OperationResult, error)
    SetName(ctx context.Context, room, name string) (OperationResult, error)
    SetRemark(ctx context.Context, room, remark string) (OperationResult, error)
    SetAnnouncement(ctx context.Context, room, content string, infoVersion uint32) (OperationResult, error)
    SetDisplayName(ctx context.Context, room, displayName string) (OperationResult, error)
    SetSavedToContacts(ctx context.Context, room string, enabled bool) (OperationResult, error)
    Quit(ctx context.Context, room string) (OperationResult, error)
}
```

## 消息与媒体

类型放 message.go/cdn.go，所有 source Reader 是借用对象。`UploadSource` 字段为 `Reader io.Reader`、`URL string`、`Name string`、`Size int64`；未知 Size 为零。Reader 非 nil 时优先使用 Reader，不访问 URL；URL 仅在没有 Reader 时作为资源来源，不能当已上传 CDN FileID。`VideoSource` 字段为 `Video UploadSource`、`Thumb *UploadSource`。Embed 给 Core 所需 Closer 用 io.NopCloser，Core 关闭包装不能关闭 plugin/SDK 原 Reader。adapter 自己打开文件/URL 时只关闭它自己取得的 Closer。输出 writer 同样借用。

HTTP 没有 Reader 时，CDN 使用 Core 原生 URL 输入，普通来源传 `url`，视频正文传 `video_url`，可选封面传 `thumb_url`；存在 Reader 时对应发送 `file`、`video_file`、`thumb_file` multipart part 并省略该来源的 URL，不先下载再重新上传。正文与封面分别选择来源，可以一项 Reader、一项 URL。个人头像通过 `file`/`url` 上传；小程序头像保留原 `image_url` JSON 模式，并支持 `file` multipart。调用 Core 的 HTTP 请求仍使用普通有界 RequestTimeout 和原 ctx；URL 的读取由 Core 执行，Frame 不因此对资源站点发带 Core Token 的请求

Embed 没有 Reader 且有 URL 时在当前 message/cdn 域内用标准库 `http.NewRequestWithContext` 建绝对 HTTP/HTTPS URL 的 GET，通过不带 Core 鉴权的资源客户端取得 Body，再流式交给 Core，不整文件 ReadAll、不新建 transport 包。资源请求从调用 ctx 派生 15s 子期限，调用方期限更早时仍以更早者为准；子 ctx 保留到 Core 完成读取或调用结束，不能在返回 Body 后立即 cancel。响应非 2xx、建请求失败或网络/读流失败都返回带本次来源操作的 coreport 错误，资源 HTTP 状态不是 Core 业务码，资源站点的 401 也不解释为 Core 鉴权拒绝。context 取消/期限错误保留 errors.Is 链，不重试写操作

Embed 资源 GET 不设置 Core Bearer、Core Cookie 或 Core 请求头，也不复用会附加这些信息的 Core 客户端；重定向请求同样不带这些信息。自己取得的响应 Body 在错误路径和成功调用结束后都由本域用闭包 defer 关闭，不能把关闭所有权转给外部 Reader。借用 Reader 存在时完全跳过 GET，取消不能用关闭插件原 Reader 的方式实现。个人/小程序头像的 URL 输入由 Embed 在对应 adapter 操作中获取；借用 Reader 不关闭，adapter 自开资源负责关闭

`UploadPurpose` 为 Frame string 枚举：`UploadChat="chat"`、`UploadRecord="record"`。朋友圈有独立方法，不把目的设置为任意字符串。

| 类型 | 精确字段 |
| --- | --- |
| ClientID | `Number *uint64`、`Text *string`，两者互斥；保留数字与原字符串来源 |
| SendReceipt | `Receiver string`、`ID *uint64`、`NewID *uint64`、`ClientID ClientID`、`CreateTime *int64`、`Type *int32`、`Code int64`、`Message string`、`AESKey *string`、`ExtendXML *string`、`Media *MediaResult`；Media 只保留实际发送响应确认的资源字段 |
| SendResult | `Receipts []SendReceipt`、`Result OperationResult` |
| RevokeResult | `Introduction *string`、`SystemWording *string`、`Result OperationResult` |
| VoiceDownloadParams | `ID uint64`、`NewID uint64`、`Size uint32` |
| VoiceTranscribeParams | `ID uint32`、`NewID uint64`、`Size uint32`、`Format int32` |
| QuoteReference | `Type int32`、`NewID uint64`、`FromUser string`、`ChatUser string`、`DisplayName string`、`Content string`、`Source string`、`CreateTime uint64` |
| DownloadParams | `Type MediaType`、`FileID string`、`AESKey string`、`Size uint64`、`Name string` |
| MediaType | Frame string 枚举 `MediaImage="image"`、`MediaVideo="video"`、`MediaVideoCover="video_cover"`、`MediaFile="file"` |
| MediaResult | `FileID *string`、`URL *string`、`FileKey *string`、`AESKey *string`、`Size *uint64`、`MD5 *string`、`Head256MD5 *string`、`Format *string`、`NewMD5 *string`、`VideoFileID *string`、`EncryptVersion *int32`、`Width *uint32`、`Height *uint32`、`Duration *float64`、`Thumb *MediaThumbnail`、`NewMessageID *uint64`、`CreateTime *int64`、`HitMD5 *bool`、`FileType *uint32` |
| MediaThumbnail | `FileID *string`、`URL *string`、`AESKey *string`、`Size *uint64`、`MD5 *string`、`Head256MD5 *string`、`Width *uint32`、`Height *uint32`、`FileType *uint32` |

Record/RecordItem/RecordSource/RecordMedia/RecordEmoji/RecordPosition/Note/Music/ImageInfo/VideoInfo/FileInfo 是 Frame 自有参数，字段完整定义取 [消息参数字段表](../../adapters/接入能力映射.md#消息嵌套参数和返回)；这些 DTO 的同名 Go 字段按该表转换 MixedCaps，日期/数值使用表内宽度，类型均声明在 message.go，不引用或匿名嵌入 Core。ImageInfo/FileInfo 等参数是已有资源，与上传 MediaResult 不共用输入类型。

```go
type Message interface {
    SendText(ctx context.Context, receiver, content, remind string) (SendResult, error)
    SendEmoji(ctx context.Context, receiver, md5 string, source UploadSource, referID uint64) (SendResult, error)
    SendImage(ctx context.Context, receiver string, source UploadSource, referID uint64) (SendResult, error)
    SendVoice(ctx context.Context, receiver string, source UploadSource, duration, format int32) (SendResult, error)
    SendVideo(ctx context.Context, receiver string, source VideoSource, duration uint32, referID uint64) (SendResult, error)
    SendPat(ctx context.Context, receiver, pattedUsername string) (SendResult, error)
    SendQuote(ctx context.Context, receiver, content string, refer QuoteReference) (SendResult, error)
    SendApp(ctx context.Context, receiver, xml string, kind int32) (SendResult, error)
    SendRecord(ctx context.Context, receiver string, params Record) (SendResult, error)
    SendNote(ctx context.Context, receiver string, params Note) (SendResult, error)
    SendFile(ctx context.Context, receiver string, source UploadSource) (SendResult, error)
    SendLink(ctx context.Context, receiver, title, description, url, thumbURL string) (SendResult, error)
    SendMusic(ctx context.Context, receiver string, params Music) (SendResult, error)
    SendPosition(ctx context.Context, receiver, label, name string, longitude, latitude, scale float64) (SendResult, error)
    SendNameCard(ctx context.Context, receiver, username, nickname, alias string) (SendResult, error)
    Revoke(ctx context.Context, receiver string, newID, clientID, createTime uint64) (RevokeResult, error)
    DownloadVoice(ctx context.Context, params VoiceDownloadParams) ([]byte, error)
    TranscribeVoice(ctx context.Context, params VoiceTranscribeParams) (string, error)
    ForwardXMLImage(ctx context.Context, receiver, xml string) (SendResult, error)
    ForwardXMLVideo(ctx context.Context, receiver, xml string) (SendResult, error)
    ForwardXMLFile(ctx context.Context, receiver, xml string) (SendResult, error)
    ForwardCDNImage(ctx context.Context, receiver string, params ImageInfo) (SendResult, error)
    ForwardCDNVideo(ctx context.Context, receiver string, params VideoInfo) (SendResult, error)
    ForwardCDNFile(ctx context.Context, receiver string, params FileInfo) (SendResult, error)
}

type CDN interface {
    UploadImage(ctx context.Context, source UploadSource, purpose UploadPurpose) (MediaResult, error)
    UploadVideo(ctx context.Context, source VideoSource, purpose UploadPurpose) (MediaResult, error)
    UploadFile(ctx context.Context, source UploadSource) (MediaResult, error)
    UploadMomentsImage(ctx context.Context, source UploadSource) (MediaResult, error)
    UploadMomentsVideo(ctx context.Context, source VideoSource) (MediaResult, error)
    DownloadTo(ctx context.Context, params DownloadParams, target io.Writer) error
}
```

SendVoice duration 毫秒，SendVideo duration 秒，CDN 结果 Duration 为秒 float64。Revoke 完整接收 Core 的 newID/clientID/createTime 三个 uint64 参数，两种 adapter 均原值传递；SDK 仅有 signed id 的校验、范围转换和另外两个参数的默认零值选择由 host 完成。不存发送索引。SendReceipt.ID/NewID 使用服务器实际无符号值，转 SDK int64 时由 host 做范围检查；Core 某类 video.id 为 signed，各来源保留原始宽度和符号，负值不能强转 unsigned 后伪造巨大 ID。

MediaResult.Format 对应明确的 format；NewMD5、VideoFileID 对应视频返回的 new_md5、video_file_id，不能在转换时丢弃后再要求插件猜出。EncryptVersion 仅在实际来源有该字段时填写，CDN 上传未提供时保持 nil。发送响应含 file_id/aes_key 等已确认资源时转换到 SendReceipt.Media；缺失资源结果则为 nil，不凭本机文件名或消息 ID 造 CDN 信息。

`CDNImageData` 保留图片上传的原始缩略图字段。聊天图片的 ThumbSize、ThumbMD5、ThumbWidth、ThumbHeight 是随正文 CDN 资源返回的缩略图描述，没有独立资源标识；adapter 仅在 Core 明确返回 ThumbID 时将其投影为 `MediaResult.Thumb`。共享 host 转成 SDK 上传结果时，以正文 FileID/AESKey 作为聊天缩略图引用并保留 Core 给出的实际大小、摘要和尺寸，供后续图片投递使用。记录用途使用独立缩略图，adapter 即使遇到缺失 ThumbID 的残缺字段也保留该结果供 host/SDK 按格式错误拒绝，不得将聊天缩略图描述误当独立资源。

emoji 仅 MD5 的入口 Reader/URL 可以都无；其他需源的入口要求 Reader 非 nil 或 URL 非空，URL 存在时不能仅因 Reader 为 nil 而拒绝。VideoSource.Video 同样至少有一项来源，Thumb 为 nil 表示未提供封面；Thumb 非 nil 时也须有 Reader 或 URL，不能把两者都无的封面当空文件。传入 Reader 由调用方按本次调用期限保证可读，cancel 会中止网络/读取链，但 adapter 不能为了打断未知 reader 而主动 Close 插件对象。SDK 管理跨进程 stream 的停止，adapter 仅关闭本次 HTTP Body、Pipe 和自己的包装。

## 其余域命名

| 接口 | 必选方法名 |
| --- | --- |
| Favorite | GetInfo、BatchGetItems、BatchDelete、Sync、Share、CheckCDN |
| Label | List、Add、Delete、Update、ModifyContactLabels |
| Miniapp | JSLogin、QrcodeAuthLogin、GetRuntimeSession、GetSessionQRCode、OperateWxData、CloudCallFunction、SendVerifyCode、CheckVerifyCode、GetAllMobile、AddMobile、DelMobile、GetRandomAvatar、AddAvatar、UploadAvatarImg、GetRecord、AddRecord、GetUserOpenID、OauthSdkApp、ThirdAppGrant |
| Moments | Timeline、UserPage、Detail、Post、Comment、Operate、Sync、Delete、SetPrivacy |
| Official | Follow、Quit、MpGetA8Key、JSAPIPreVerify、OauthAuthorize、ReadArticle、LikeArticle |
| Payment | GetBankCardList、GeneratePayQCode、CollectMoney、QueryHongBaoDetail、QueryHongBaoList、GrabHongBao |
| User | GetProfile、UpdateProfile、UploadAvatar、GetQRCode、SetPrivacy、SetAlias、GetSafetyInfo、DelSafeDevice、ReportMotion |

方法参数按接入清单中的 Embed 输入语义，禁止 generic any。上述七个域的结构名一律添加所属域前缀 Favorite、Label、Miniapp、Moments、Official、Payment、User，保留输入的 Param/Params 后缀，结果将来源 Response 后缀替换为 Result；来源本来以 Result 结尾时不重复添加。原始标量仍直接使用对应 Go 类型，数组元素的专用结构同样加域前缀。例如 TimelineParams → MomentsTimelineParams，TimelineResponse → MomentsTimelineResult，两个 SyncResult 分别为 FavoriteSyncResult 和 MomentsSyncResult，PhoneItem → MiniappPhoneItem，避免同一个 coreport 包内重名

各方法统一首参 ctx，随后为清单中保持顺序的标量或该域专用参数，返回新建的 Frame 结果及 error；原 Core 只返回 error 的方法仍仅 error，不创造假 data。首批 Contact/Chatroom/Message/CDN 已固定的结构名不再追加域前缀。Moments.Delete(ctx,id uint64) 和 SetPrivacy(ctx,id uint64,public bool) 由 Embed 映射 Operate，名字固定。F01 必须在所属 coreport 文件完整声明其余域的方法和字段，再允许 F04 按域实现；adapter agent 不独立决定共享名字。

## 返回对象所有权

域调用返回值由 adapter 新建并移交调用方，adapter 不保存后续可变引用；字段 pointer/数组保留本次响应事实。caller 转 SDK 或缓存后，cache 负责其读返回/事件 before 的必要复制。同步源不得修改已交 Event，parser 不对任意 Core 对象做回写。生命周期、sink、输入 reader、输出 writer 的所有权是相互独立的，不能 Close reader 代替停止 source。

## 已落地的来源结构与方法补充

2026-11-23 按当前 Core schema 补齐来源结构。`<域>.go` 放接口、输入参数及已确认的读取投影，`<域>_data.go` 放完整来源字段和嵌套类型，`common_data.go` 放 wrapper、Buffer、基础响应和操作日志结果。所有类型由 Frame 独立声明，不导入 Core 或 SDK；JSON 标签使用原始字段名，不将 SDK 数据形状作为来源 schema

### 首批读取投影与完整来源

以下来源字段必须按实际响应填充；读取投影只复制来源已确认的值。完整来源保留 wrapper、原始字段存在性和原始整数类型，是发生投影歧义时的依据。不得把多个来源拼装成一个虚构的原始响应，不新增整事件 clone

| 读取对象 | 完整来源字段 |
| --- | --- |
| `ContactData` | `Raw *ContactRecord` 对应 ModifyContact |
| `MemberData` | `Raw *MemberRecord` 对应通用成员通知；`ListEntry *RoomMemberEntry` 对应完整群名单；`ContactEntry *ContactMemberEntry` 对应联系人群扩展；`OperationEntry *RoomMemberRecord` 对应创建/增删群成员结果；每次只填真实来源 |
| `ContactQueryResult` | `Raw *ContactQueryData` 保留原始 contact_list、code、ticket 及发送票据；原有 Items 只在身份与状态对应关系已确认时提供 |
| `SearchContactResult` | `Raw *SearchContactData`，外壳和条目分别保留，不能将外壳 signed 标志转为条目的 unsigned 标志 |
| `ContactOperationResult` | `Raw *ContactOperationData` 保留 VerifyUserResponse |
| `ChatroomInfo` / `QRCodeResult` / `ChatroomMembers` / `ChatroomCreateResult` | 分别使用 `Raw *RoomInfoData`、`Raw *QRCodeData`、`Raw *RoomMembersData`、`Raw *RoomCreateData` |
| `ChatroomOperationResult` | `Added *RoomAddMembersData`、`Removed *RoomRemoveMembersData`、`BaseResponse *BaseResponseData` 分开；同时保留来源实际提供的 `Items` 与 `Result`，邀请只填实际 `BaseResponse` |
| `OperationResult` | `Raw *OperateData` 保存操作日志结果；仅有基础响应的其他来源填 `BaseResponse`，不编造操作日志 |
| `IncomingMessage` | `Raw *IncomingMessageData` 保留图片 Buffer、状态、序列和各原始 optional 标量 |
| 其他同步 payload | 各自 `Raw` 对应 `UserRecord`、`ContactDeletionData`、`AvatarChangeData`、`FunctionSwitchData`、`UserExtendRecord`、`MemberQuitData`、`MemberDisplayNameData` |
| `SendResult` | `Text`、`Image`、`Voice`、`Video`、`Emoji`、`App`、`Pat` 保存各发送来源完整响应；每次只填实际响应种类 |
| `RevokeResult` | `Raw *RevokeMessageData` |
| `MediaResult` | `Image *CDNImageData`、`Video *CDNVideoData`、`File *UploadFileData`、`MomentsImage *UploadMomentsImageData`、`MomentsVideo *UploadMomentsVideoData` 分别保留来源 |

`StringValue`、`UInt32Value`、`UInt64Value` 的外层指针区分 wrapper 缺失和空外壳，内部 Value 按 protobuf wrapper 的非 optional 语义保存。`BufferData{Size,Data}` 和 `TextBufferData{Size,Value}` 是两种独立结构，不用同一字节字段代替。仅 byte 来源继续使用 `[]byte`；工具、成员、授权范围、设备等对象均使用具体结构

视频原始消息 ID 在 `UploadVideoData.ID *int64` 中保留；负值不能填入无符号的 SendReceipt.ID。没有消息时间的来源保持缺失。SendText 对应 HTTP 的文本操作，Embed 调用 Core 的 typ 固定为 1；拍一拍和引用回复分别使用新方法。SendEmoji/SendImage/SendVideo 的 referID 与 Core 当前参数一一对齐，零表示不引用；SendQuote 原样接收 `QuoteReference{Type,NewID,FromUser,ChatUser,DisplayName,Content,Source,CreateTime}`，字段缺失保持零值，由 Core 按当前会话来源校验，未知或缺失字段不得从当前账号或接收者猜出

### 其余七域的固定结果名

| 接口 | 方法 → 结果类型 |
| --- | --- |
| Favorite | GetInfo → `FavoriteGetInfoResult`；BatchGetItems → `FavoriteBatchGetItemResult`；BatchDelete → `FavoriteBatchDeleteItemResult`；Sync → `FavoriteSyncResult`；Share → `FavoriteShareResult`；CheckCDN → `FavoriteCheckCDNResult` |
| Label | List → `LabelGetContactListResult`；Add → `LabelAddContactResult`；Delete → `LabelDeleteContactResult`；Update → `LabelUpdateContactResult`；ModifyContactLabels → `LabelModifyContactListResult` |
| Miniapp | JSLogin → `MiniappJSLoginResult`；GetRuntimeSession → `MiniappGetRuntimeSessionResult`；OperateWxData/CloudCallFunction → `MiniappJSOperateResult`；SendVerifyCode → `MiniappPostVerifyCodeResult`；CheckVerifyCode/AddMobile → `MiniappCheckVerifyCodeResult`；GetAllMobile → `[]MiniappPhoneItem`；GetRandomAvatar → `MiniappOAuthGetRandomAvatarResult`；UploadAvatarImg → `MiniappOAuthAddAvatarImageResult`；GetRecord → `MiniappGetUsageRecordResult`；GetUserOpenID → `MiniappBizJSAPIGetUserOpenIDResult`；OauthSdkApp → `MiniappSDKOAuthAuthorizeConfirmResult` |
| Moments | Timeline/UserPage/Detail/Post/Comment/Operate/Sync → 对应 `Moments...Result`；Delete/SetPrivacy → `MomentsOperateResult` |
| Official | Follow → `OfficialVerifyUserResult`；Quit → `OfficialOperateResult`；MpGetA8Key → `OfficialGetA8KeyResult`；JSAPIPreVerify → `OfficialJSAPIPreVerifyResult`；OauthAuthorize → `OfficialOauthAuthorizeResult`；ReadArticle/LikeArticle → `OfficialArticleResult` |
| Payment | GetBankCardList/CollectMoney → `PaymentTenPayResult`；GeneratePayQCode → `PaymentF2FQRCodeResult`；红包三方法 → `PaymentHongBaoResult` |
| User | GetProfile → `UserGetProfileResult`；UpdateProfile/SetPrivacy → `UserOperateResult`；UploadAvatar → `UserUploadAvatarResult`；GetQRCode → `UserGetQRCodeResult`；SetAlias → `UserGeneralSetResult`；GetSafetyInfo → `UserGetSafetyInfoResult`；DelSafeDevice → `UserDeleteSafeDeviceResult`；ReportMotion → `UserUploadDeviceStepResult` |

原来仅返回 error 或 string 的方法继续保持。其余输入参数和精确签名以同目录 Go 接口为准，下列宽度与所有权已对照 Core 校正：

- `Miniapp.OperateWxData(ctx, appID string, data json.RawMessage, operate int32)`；CloudCallFunction 不带 operate；`UploadAvatarImg(ctx, appID string, source UploadSource)` 接收借用 Reader 或 URL，Embed 对 Reader 先上传 CDN 再将 URL 传给 Core；输入 JSON 与 `MiniappJSOperateResult.Data []byte` 独立
- `MomentsPostParams.Privacy uint32`、`ImagesURL string`（逗号分隔）；媒体输入为 `MomentsPostFile{Size int64, Open func() (io.ReadCloser,error)}`，每次 Open 返回本次调用独占、可由接入域关闭的流，与 UploadSource.Reader 的借用契约不同
- `MomentsCommentParams.Type uint32`、`ReplyCommentID int32`、`ReplyCommentID2 uint64`、`ObjectCreateTime int32`；`MomentsOperation.Type uint32`
- `MomentsSyncResult.Unknown []*CommandData` 只保留 Core 实际提供的诊断命令，不进入普通 Event 或 SDK 公共消息
- `OfficialJSAPIPreVerifyParams.Scene uint32`，A8Key 中的权限、scope、HTTP header 和 Buffer 均保留嵌套结构
- `PaymentCollectMoneyParams.InvalidTime string`、`PaymentGrabHongBaoParams.InWay int`；TenPay 使用 TextBuffer，HongBao 使用 Buffer，不能以单一 PaymentResponse 混合
- `User.UploadAvatar(ctx, source UploadSource)` 支持借用 Reader 与 URL，Reader 优先；HTTP 将 URL 原样交给 Core，Embed 自行取得的 URL 流由 adapter 关闭
- `User.ReportMotion(ctx, deviceID, deviceType string, stepCount int64)`；GetProfile 的用户资料使用完整 UserRecord，不复用联系人结构

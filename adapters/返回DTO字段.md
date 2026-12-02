# Core HTTP 返回 DTO 字段

本表补充 [接入能力映射](接入能力映射.md)，记录当前 Core 正式操作返回 data 的字段形状。HTTP 域自行声明未导出结构；共享结果在 coreport 对应域，Embed 直接从同语义字段转换。本文件是 schema 依据，不是允许共享接口导出 Core 类型。核对日期 2026-11-23，来源 Core `proto/source`、`proto/generate/<域>/v3/*.pb.go` 的 JSON 标签及服务自定义结果，未读取 data。完整嵌套声明已落在 coreport 的 `<域>_data.go`，对应关系见 [契约补充](../internal/coreport/API契约.md#已落地的来源结构与方法补充)

`?` 表示 optional/可缺失字段，DTO 使用指针；`[]` 是数组；`W` 是 StringValue 对象（`{"value":"..."}`，明确空 wrapper 可以 `{}`）；`B` 是 Buffer 对象，实际 bytes 内容在 data 中、JSON Base64。整数直接解码到明确宽度，不先经 float64。每个响应可有 base_response，其中 code(int32)、message(W) 为协议业务状态；普通 HTTP 外壳还有独立 code/message，须分别识别。

## 联系人与群

| 返回 data | 主要业务字段及类型 |
| --- | --- |
| contact.List | []string，已经自动分页 |
| GetContactResponse | contact_count:int32?、contact_list:[]ContactDTO、code:[]int32、ticket:[]TicketDTO、send_message_ticket_list:[][]byte |
| SearchContactResponse | username/nickname/nickname_jianpin/nickname_quanpin:W?；gender:枚举值?；avatar_buffer:B?；province/city/signature/verify_info/weibo/alias/weibo_nickname/album_bg_image_id/country/brand_list/big_avatar_url/small_avatar_url/antispam_ticket/kf_worker_id/popup_info_msg:string?；personal_card/contact_count/match_type/open_im_contact_count:uint32?；verify_flag/weibo_flag/album_style/album_flag:int32?；sns_user_info/customized_info:对象?；contact_list/open_im_contact_list:数组；response_buffer:B? |
| VerifyUserResponse | username:string? |
| CreateChatroomResponse | topic/topic_jianpin/topic_quanpin/chatroom:W?、member_count:uint32?、member_list:[]MemberDTO、avatar_buffer:B?、big_avatar_url/small_avatar_url:string? |
| AddChatroomMemberResponse / DeleteChatroomMemberResponse | member_count:uint32?、member_list:[]MemberDTO；MemberDTO 保留对应用户名及逐项成员状态 |
| InviteChatroomMemberResponse / ChatroomAdminResponse / SetChatroomAnnouncementResponse | 业务确认来自 base_response，无虚构成员列表 |
| GetChatroomInfoDetailResponse | announcement/announcement_editor:string?、info_version/announcement_publish_time/status/business_type:int32?、tools:对象? |
| ListMembersResponse | chatroom:string?、server_version:int32?、result:对象?；result.count:uint32?、result.list:[]MemberInfoDTO、result.info_mask:uint32? |
| GetQRCodeResponse | qrcode_buffer:B?、style:uint32?、footer_wording/revoke_qrcode_id/revoke_qrcode_wording:string? |

ContactDTO 对应同步 ModifyContact，实际共同字段为 username/nickname/remark:W?、gender:枚举值?、avatar_buffer:B?、alias/province/city/signature/country/big_avatar_url/small_avatar_url:string?。contact_type/verify_flag/bit_mask/bit_value:uint32? 是彼此独立的原始字段，adapter 按原值和存在性转交 coreport；类型识别由共享 parser/host 完成，不能把任意数值当 SDK 联系人类型。群扩展另有 chatroom_owner:string?、members:对象?；members.count:uint32?、members.list:数组，群 members 出现性单独保存。外层 code 数组与 contact_list 的对应方式需用人工不同返回码样本核对，不能未经证据强行按数组拼接所有项

以下是已确认的原始字段来源与转换边界，精确类型取 [Coreport API 契约](../internal/coreport/API契约.md#资料与操作结果)。HTTP 与 Embed 仅保留对应来源，SDK 类型、角色和跨响应补全均由共享 parser/host 处理：

| Frame 字段或含义 | 实际来源与转换边界 |
| --- | --- |
| 原始联系人身份字段 | 对应来源的 ContactType、VerifyFlag、BitMask、BitValue 原值保留，不生成 Kind。SDK Type 由共享 parser/host 根据这些字段与已确认上下文判断；规则见 [parser 方案](../internal/parser/设计方案.md#固定外部接口) |
| ContactData.AvatarData | ModifyContact、SearchContactResponse/SearchContactItem、CreateChatroomResponse 的 avatar_buffer.data。data 缺失为 nil，明确出现的空 data 为非 nil 空 slice；仅 Buffer 外壳出现不表示清空。Core JSON 可能省略空 data，HTTP 不复原被省略的意图，不下载 URL 伪造图片 |
| 创建群原始响应 | CreateChatroomResponse 的 chatroom/topic/头像、member_count 和逐项 member_list 完整保留；不附加 Kind/Type。共享 host 据已确认创建结果构造 SDK 群联系人，不以请求人数补造群人数 |
| MemberData 的群内资料 | ListMembersResponse.result.list 含 username/nickname/display_name/big_avatar_url/small_avatar_url:string?、flag:uint32?、inviter_username:string?。ModifyContact.members.list 对应 chatroom_member_flag，并另有 extend_xml；没有 Alias、地区、签名或 Ticket |
| 成员详情中的公开个人资料 | MemberDetail 原样保留 GetContactResponse.contact_list 的 ModifyContact；共享 host 再与本次 room、对应 username 的名单项组合，补 SDK Alias、Remark、头像、地区和签名，不丢掉已有群内资料 |
| 原始申请票据数组 | GetContactResponse.ticket 是带 username:string?、ticket:string? 的 VerifyUserValidTicket 数组，按来源完整保留，adapter 不生成 ContactItem.Ticket 或 MemberData.Ticket。共享 host 根据明确 username 关联后填 SDK Member.Ticket；无匹配保持缺失，明确空票据保留空值。send_message_ticket_list 是另一种发送票据，不能替代 |
| MemberData 的操作响应资料 | Create/Add/DeleteChatroomMemberResponse 的 MemberDTO 含 username/nickname/remark:W?、status:uint32?、gender:枚举值?、contact_type/verify_flag:uint32?、country/province/city/signature:string?，没有头像、Alias、DisplayName、Inviter 或独立 Role；status 属逐项操作结果，不能当 Role |
| 通用 ModifyChatroomMember | 有 username/nickname/remark:W?、gender:枚举值?、avatar_buffer:B?、alias/country/province/city/signature/头像 URL:string?，没有来源群、群内昵称或邀请人；不能猜群归属 |
| 原始成员标志与角色边界 | adapter 只保留 flag/chatroom_member_flag 和操作 status，不生成 Role。共享 parser/host 依据已确认群主及其他可靠资料赋 SDK Role；未确认的位义不推断 Member/Admin |

SDK Member 当前有 Alias、Country、Province、City、Signature、Inviter、Ticket 与 Avatar，没有 Gender 或好友布尔字段。只转已确认的公开字段；群 MemberInfoDTO 的群内昵称和通用联系人昵称分开。缺失与明确空字符串使用 pointer 保留，图片 data 使用真实字段 presence；Embed 不只用 GetX，HTTP 不把缺失 data 解码成明确清空。好友、特殊账号与群成员角色的未知来源不能因字段默认值而被授予确定类型

## 消息发送与资源

| 返回 data | 字段及类型 |
| --- | --- |
| SendMessageResponse | count:int32?、list:[]Result、unknown:int32?；Result.code:int64?、receiver:W?、id/client_id/new_id:uint64?、create_time/server_time/type:uint32? |
| RevokeMessageResponse | introduction/sys_wording:string? |
| UploadImageResponse | id/size/offset/chunk_size/create_time:uint32?、new_id:uint64?、client_id/sender/receiver:W?、aes_key/file_id/extend_xml:string? |
| UploadVoiceResponse | sender/receiver/client_id:string?、offset/create_time/id/duration/end_flag/cancel_flag:uint32?、size:int32?、new_id:uint64? |
| UploadVideoResponse | client_id/aes_key/extend_xml:string?、id/thumb_offset/video_offset/action_flag:int64?、new_id:uint64?；没有 sender/receiver/create_time |
| UploadEmojiResponse | count:int32?、result:[]Result、action_flag:uint32?；Result.code/offset/size:int32?、md5:string?、id:uint32?、new_id:uint64? |
| SendAppMessageResponse | app_id/sender/receiver/client_id/aes_key/extend_xml:string?、id:uint32?、create_time/type/action_flag:int32?、new_id:uint64? |
| SendPatResponse | base_response:对象?、self_message/suffix:string?、id:uint64?、suffix_version:int64?；不提供 new_id 或 create_time |
| DownloadVoice / TranscribeVoice | HTTP 分别返回二进制和外壳内 string，不是 Core 的 CGI 分片 proto |
| UploadImageResult | aes_key/file_id/file_md5/thumb_md5/thumb_id/thumb_aes_key/format/head256_md5/thumb_head256_md5:string?；new_msg_id:uint64?；create_time/file_size/file_width/file_height/thumb_size/thumb_width/thumb_height/file_type/thumb_file_type:uint32?；hit_md5:bool? |
| UploadVideoResult | aes_key/file_id/file_md5/thumb_id/new_md5/video_file_id/thumb_aes_key/thumb_md5/thumb_head256_md5:string?；file_size/thumb_size/thumb_width/thumb_height/video_width/video_height/file_type/thumb_file_type:uint32?；duration:float64?；hit_md5:bool? |
| UploadFileResult | aes_key/file_id/file_md5:string?、file_size:uint32?、hit_md5:bool? |
| UploadMomentsImageResult | file_url/thumb_url/file_key/file_md5:string?、image_width/image_height/file_size:uint32? |
| UploadMomentsVideoResult | file_url/thumb_url/file_id/file_key/file_md5:string?、file_size/video_width/video_height:uint32?、duration:float64? |

上传结果是资源信息，只有 message 发送响应才构成发送回执。CDN duration 为 float64，消息 Video 参数为 uint32 秒，做业务可接受的检查转换；不可顺手把 ID 也转 float64。

## 收藏与标签

| 返回 data | 字段及类型 |
| --- | --- |
| Favorite GetInfoResponse | used_size/total_size/max_file_size:uint64?、max_auto_upload_size/max_auto_download_size:int32? |
| BatchGetItemResponse | count:uint32?、objects:[]ObjectDTO |
| BatchDeleteItemResponse | count:uint32?、results:[]Result；Result.code:int32?、id:uint32? |
| ShareResponse | url_count:uint32（非 pointer）、url_list:[]W |
| CheckCDNResponse | count:uint32?、result:[]Result；Result.id/md5/head256_md5/url/aes_key/media_id:string?、size:uint32?、encrypt_version/status/data_status:int32? |
| favorite.SyncResult | items:[]收藏变更元数据、key:[]byte、has_more:bool；正文另取批量条目 |
| Label GetContactListResponse | count:uint32?、list:[]Pair；Pair 按标签 ID/name 转换 |
| AddContactResponse | count:uint32?、list:Pair?；这里 list 为对象，不是数组 |
| DeleteContactResponse / UpdateContactResponse / ModifyContactListResponse | 业务确认来自 base_response |

## 小程序

| 返回 data | 字段及类型 |
| --- | --- |
| JSLoginResponse | jsapi_result:Result?、code/app_name/app_icon/openid/session_key/session_ticket/state/signature:string?、scope_info:对象?、lifespan:int32? |
| JSOperateResponse | jsapi_result:Result?、data:[]byte、scope_info:对象?、app_name/app_icon/cancel_wording/allow_wording/apply_wording:string? |
| GetRuntimeSessionResponse | session_id:string?、expire:uint32? |
| QrcodeAuthLogin / GetSessionQRCode / ThirdAppGrant | string，成功 data 不是对象 |
| PostVerifyCodeResponse | status:uint32? |
| CheckVerifyCodeResponse | status:int32?、encrypted_data/iv/show_mobile/cloud_id:string? |
| GetAllMobile | []PhoneItem，来源服务自定义结构，手机号展示与内部值保持实际字段 |
| OAuthGetRandomAvatarResponse | nickname/avatar_url/file_key:string? |
| OAuthAddAvatarImageResponse | file_key/cdn_url:string? |
| GetUsageRecordResponse | result:Result?、star_list/history_list:[]ItemDTO、status:uint32? |
| BizJsApiGetUserOpenIdResponse | open_id/nickname/avatar_url/signature:string?、friend_relation:uint32? |
| SDKOAuthAuthorizeConfirmResponse | redirect_url/token/user_confirm_redirect_url/user_confirm_wording:string? |
| DelMobile / AddAvatar / AddRecord | 成功仅 error=nil，HTTP data 可以不存在 |

请求 operate/cloud 的 data 为 RawMessage 原始 JSON，而返回 JSOperateResponse.data 为 bytes，在 HTTP 是 Base64；两个方向不能复用同一错误的字段类型。

## 朋友圈、公众号、支付和账号

| 返回 data | 字段及类型 |
| --- | --- |
| TimelineResponse | first_page_md5:string?；object_count/new_request_time/object_count_for_same_md5/control_flag/advertise_count/recommend_count/delete_advertise_count/unread_count:uint32?；object_list:[]MomentsObjectDTO、server_config:对象?、advertise_list/recommend_list:数组、session:B?、delete_advertise_list:[]UInt64Wrapper、unread_list:[]uint64 |
| UserPageResponse | first_page_md5/return_tips:string?、object_count/object_total_count/new_request_time/object_count_for_same_md5:uint32?、object_list:[]MomentsObjectDTO、server_config:对象?、limited_id/continue_id:uint64? |
| DetailResponse / CommentResponse | object:MomentsObjectDTO? |
| PostResponse | object:MomentsObjectDTO?、spam_tips:string? |
| Moments OperateResponse | count:uint32?、list:[]int32，按实际逐项业务码处理 |
| moments.SyncResult | objects:[]MomentsObjectDTO、operations:[]互动DTO、unknown:[]诊断命令、key:[]byte、has_more:bool；unknown 不转换为 SDK 公共原始命令 |
| Official GetA8KeyResponse | full_url/a8_key/action_code/title/content/user_name/share_url/antispam_ticket/ssid/mid/wording/avatar/menu_wording:string?；jsapi_permission:对象?、general_control:UInt32Wrapper?、deep_link:UInt64Wrapper?；scope_count/http_header_count:uint32?、scope_list/http_header_list:数组、jsapi_control_bytes/cookie:B? |
| JSAPIPreVerifyResponse | jsapi_result:对象?（code:int32?、error/json:string?）、verify_info_list/domain_path_list:[]string、app_avatar_url/app_nickname:string? |
| OauthAuthorizeResponse | scope_list:[][]byte、app_name/app_icon_url/redirect_url:string?、is_recent_has_auth/is_silent_auth/is_call_server_when_confirm:bool? |
| ArticleResult | response_body:string，保留服务返回字符串，域内按用途解析 |
| TenPayResponse | text:TextBuffer?、code:int32?、message:string?、cgi_cmd:枚举?、error_type:int32?、error_message:string? |
| HongBaoResponse | text:B?、code:int32?、message:string?、cgi_command/error_type:int32?、error_message:string? |
| F2FQrcodeResponse | qrcode_url/qrcode_data:string?、expire_time:uint32? |
| GetProfileResponse | user_info:用户资料?、user_info_ext:用户扩展? |
| UploadAvatarResponse | size/offset:uint32?、final_md5/big_avatar_url/small_avatar_url:string? |
| GetSafetyInfoResponse | info:SafetyInfoDTO? |
| DeleteSafeDeviceResponse | rest_count:uint64? |
| UploadDeviceStepResponse | device_info:SportDeviceInfoDTO? |
| GeneralSetResponse / 公共 OperateResponse | 成功确认来自 base_response，不生成空业务对象假填资料 |

字节 Buffer 和 TextBuffer 的载荷不能混用，支付域在外壳成功后继续解析其中实际业务 JSON/code。coreport 保留接入来源的完整结构，HTTP 与 Embed 逐字段转换；插件输出的裁剪与业务补全由共享 parser/host 完成。原始数据不绕过这些边界进入 SDK，不能臆造缺失权限/角色。本文的“主要业务字段”只用于阅读，不作为删除原始字段的依据

package moments

import (
	"bytes"
	"context"
	"errors"
	"math"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
	momentstype "github.com/golemwx/sdk/types/moments"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type momentsContextKey struct{}

// TestMomentsQueryMappings 验证时间线、用户页与详情参数及结果字段映射
func TestMomentsQueryMappings(t *testing.T) {
	ctx := context.WithValue(t.Context(), momentsContextKey{}, "ctx")
	object := sampleMomentsObject()
	sessionData := []byte{4, 5, 6}

	core := &momentsCore{
		timeline: func(gotContext context.Context, params coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
			requireMomentsContext(t, gotContext)
			if params.FirstPageMD5 != "timeline-md5" || params.MaxID != math.MaxUint64 ||
				params.MinFilterID != 2 || params.LastRequestTime != math.MaxUint32 ||
				params.ClientLatestID != 3 || !bytes.Equal(params.Session, []byte{1, 2}) ||
				params.UpdateScene != 4 || params.PullType != 5 ||
				params.MinIDForPrePage != 6 || params.MinIDForUnread != 7 {
				t.Fatalf("Timeline 参数映射错误: %+v", params)
			}
			return coreport.MomentsTimelineResult{
				BaseResponse:          momentsBase(0),
				FirstPageMD5:          momentsPointer("next-md5"),
				ObjectCount:           momentsPointer(uint32(1)),
				ObjectList:            []*coreport.MomentsObject{object},
				NewRequestTime:        momentsPointer(uint32(123)),
				ObjectCountForSameMD5: momentsPointer(uint32(1)),
				ControlFlag:           momentsPointer(uint32(6)),
				ServerConfig: &coreport.MomentsServerConfig{
					PostMentionLimit:      momentsPointer(int32(10)),
					CopyAndPasteWordLimit: momentsPointer(int32(20)),
				},
				AdvertiseCount: momentsPointer(uint32(1)),
				AdvertiseList: []*coreport.MomentsAdvertisement{{
					Object: &coreport.MomentsADObject{
						Object: object,
						AdXML:  &coreport.StringValue{Value: "<ad/>"},
					},
					Info: &coreport.StringValue{Value: "ad-info"},
					Pos:  momentsPointer(uint32(2)),
					RemindInfo: &coreport.MomentsRemindFriendsInfo{
						AdchatroomID: momentsPointer(uint64(3)),
					},
				}},
				Session:        &coreport.BufferData{Size: momentsPointer(uint32(len(sessionData))), Data: sessionData},
				RecommendCount: momentsPointer(uint32(1)),
				RecommendList: []*coreport.MomentsRecommendation{{
					Object: &coreport.MomentsRecommendObject{
						MomentsObject: object,
						RecommendXML:  &coreport.StringValue{Value: "<rec/>"},
					},
					Info: &coreport.StringValue{Value: "rec-info"},
				}},
				DeleteAdvertiseCount: momentsPointer(uint32(1)),
				DeleteAdvertiseList:  []*coreport.UInt64Value{{Value: 7}},
				UnreadCount:          momentsPointer(uint32(1)),
				UnreadList:           []uint64{8},
			}, nil
		},
		userPage: func(gotContext context.Context, params coreport.MomentsUserPageParams) (coreport.MomentsUserPageResult, error) {
			requireMomentsContext(t, gotContext)
			if params.Username != "alice" || params.FirstPageMD5 != "user-md5" ||
				params.MaxID != 11 || params.Source != 2 || params.MinFilterID != 3 ||
				params.LastRequestTime != 4 || params.FilterType != 5 {
				t.Fatalf("UserPage 参数映射错误: %+v", params)
			}
			return coreport.MomentsUserPageResult{
				BaseResponse:          momentsBase(0),
				FirstPageMD5:          momentsPointer("user-next"),
				ObjectCount:           momentsPointer(uint32(1)),
				ObjectList:            []*coreport.MomentsObject{object},
				ObjectTotalCount:      momentsPointer(uint32(2)),
				NewRequestTime:        momentsPointer(uint32(1234)),
				ObjectCountForSameMD5: momentsPointer(uint32(1)),
				ServerConfig: &coreport.MomentsServerConfig{
					PostMentionLimit:      momentsPointer(int32(11)),
					CopyAndPasteWordLimit: momentsPointer(int32(22)),
				},
				LimitedID:  momentsPointer(uint64(math.MaxUint64)),
				ContinueID: momentsPointer(uint64(33)),
				ReturnTips: momentsPointer("继续查看"),
			}, nil
		},
		detail: func(gotContext context.Context, id uint64) (coreport.MomentsDetailResult, error) {
			requireMomentsContext(t, gotContext)
			if id != math.MaxUint64 {
				t.Fatalf("Detail id = %d", id)
			}
			return coreport.MomentsDetailResult{BaseResponse: momentsBase(0), Object: object}, nil
		},
	}
	service, err := New(Dependencies{Core: core, State: &momentsState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	timeline, err := service.Timeline(ctx, &momentstype.TimelineParams{
		FirstPageMD5:    "timeline-md5",
		MaxID:           math.MaxUint64,
		MinFilterID:     2,
		LastRequestTime: math.MaxUint32,
		ClientLatestID:  3,
		Session:         []byte{1, 2},
		UpdateScene:     4,
		PullType:        5,
		MinIDForPrePage: 6,
		MinIDForUnread:  7,
	})
	if err != nil {
		t.Fatalf("Timeline() error = %v", err)
	}
	if timeline.GetFirstPageMD5() != "next-md5" || timeline.GetObjectCount() != 1 ||
		timeline.GetNewRequestTime() != 123 || timeline.GetObjectCountForSameMD5() != 1 ||
		timeline.GetControlFlag() != 6 || !bytes.Equal(timeline.GetSession(), []byte{4, 5, 6}) ||
		timeline.GetUnreadCount() != 1 || len(timeline.GetUnreadIds()) != 1 ||
		timeline.GetUnreadIds()[0] != 8 || len(timeline.GetDeletedAdvertisementIds()) != 1 ||
		timeline.GetDeletedAdvertisementIds()[0] != 7 {
		t.Fatalf("Timeline 结果映射错误: %+v", timeline)
	}
	if timeline.GetServerConfig().GetPostMentionLimit() != 10 ||
		timeline.GetServerConfig().GetCopyAndPasteWordLimit() != 20 {
		t.Fatalf("Timeline 服务端配置映射错误: %+v", timeline.GetServerConfig())
	}
	if len(timeline.GetObjects()) != 1 {
		t.Fatalf("Timeline 对象数量 = %d", len(timeline.GetObjects()))
	}
	assertSampleMomentsObject(t, timeline.GetObjects()[0])
	if len(timeline.GetAdvertisements()) != 1 ||
		timeline.GetAdvertisements()[0].GetInfo() != "ad-info" ||
		timeline.GetAdvertisements()[0].GetPosition() != 2 ||
		timeline.GetAdvertisements()[0].GetObject().GetDescriptionXML() != "<xml/>" {
		t.Fatalf("Timeline 广告映射错误: %+v", timeline.GetAdvertisements())
	}
	if len(timeline.GetRecommendations()) != 1 ||
		timeline.GetRecommendations()[0].GetInfo() != "rec-info" ||
		timeline.GetRecommendations()[0].GetObject().GetDescriptionXML() != "<xml/>" {
		t.Fatalf("Timeline 推荐映射错误: %+v", timeline.GetRecommendations())
	}

	page, err := service.UserPage(ctx, &momentstype.UserPageParams{
		Username:        "alice",
		FirstPageMD5:    "user-md5",
		MaxID:           11,
		Source:          2,
		MinFilterID:     3,
		LastRequestTime: 4,
		FilterType:      5,
	})
	if err != nil {
		t.Fatalf("UserPage() error = %v", err)
	}
	if page.GetFirstPageMD5() != "user-next" || page.GetObjectCount() != 1 ||
		page.GetObjectTotalCount() != 2 || page.GetNewRequestTime() != 1234 ||
		page.GetObjectCountForSameMD5() != 1 || page.GetLimitedID() != math.MaxUint64 ||
		page.GetContinueID() != 33 || page.GetReturnTips() != "继续查看" ||
		page.GetServerConfig().GetPostMentionLimit() != 11 ||
		page.GetServerConfig().GetCopyAndPasteWordLimit() != 22 {
		t.Fatalf("UserPage 结果映射错误: %+v", page)
	}
	if len(page.GetObjects()) != 1 {
		t.Fatalf("UserPage 对象数量 = %d", len(page.GetObjects()))
	}
	assertSampleMomentsObject(t, page.GetObjects()[0])

	detail, err := service.Detail(ctx, math.MaxUint64)
	if err != nil {
		t.Fatalf("Detail() error = %v", err)
	}
	assertSampleMomentsObject(t, detail.GetObject())

	sessionData[0] = 99
	object.BlackList[0].Data[0] = 'X'
	object.ChatroomList[0].Value = 99
	if timeline.GetSession()[0] != 4 || timeline.GetObjects()[0].GetBlackList()[0][0] != 'b' ||
		timeline.GetObjects()[0].GetChatroomList()[0] != 10 {
		t.Fatal("朋友圈结果与 Core 响应共享可变底层数据")
	}
}

// TestMomentsMutationMappings 验证发布、评论、操作、同步、删除与隐私映射
func TestMomentsMutationMappings(t *testing.T) {
	ctx := context.WithValue(t.Context(), momentsContextKey{}, "ctx")
	object := sampleMomentsObject()
	syncKey := []byte{9, 8}

	core := &momentsCore{
		post: func(gotContext context.Context, params coreport.MomentsPostParams) (coreport.MomentsPostResult, error) {
			requireMomentsContext(t, gotContext)
			if params.Content != "body" || params.ClientID != "client-id" || params.Privacy != 2 ||
				len(params.WithUsers) != 2 || params.WithUsers[0] != "u1" || params.WithUsers[1] != "u2" ||
				len(params.VisibleUsers) != 1 || params.VisibleUsers[0] != "v1" ||
				len(params.Blacklist) != 1 || params.Blacklist[0] != "b1" ||
				params.AppName != "app" || params.AppID != "app-id" ||
				params.ImagesURL != "https://example.invalid/1.jpg" ||
				params.VideoURL != "https://example.invalid/v.mp4" ||
				params.CoverURL != "https://example.invalid/c.jpg" ||
				len(params.Images) != 0 || params.Video != nil || params.Cover != nil {
				t.Fatalf("Post 参数映射错误: %+v", params)
			}
			return coreport.MomentsPostResult{
				BaseResponse: momentsBase(0),
				Object:       object,
				SpamTips:     momentsPointer("spam"),
			}, nil
		},
		comment: func(gotContext context.Context, params coreport.MomentsCommentParams) (coreport.MomentsCommentResult, error) {
			requireMomentsContext(t, gotContext)
			if params.ID != math.MaxUint64 || params.Username != "author" || params.Type != 2 ||
				params.Content != "reply" || params.ClientID != "comment-client" ||
				params.Receiver != "receiver" || params.ReceiverNickname != "昵称" ||
				params.ReplyCommentID != -1 || params.ReplyCommentID2 != math.MaxUint64 ||
				params.ObjectCreateTime != 1700000123 {
				t.Fatalf("Comment 参数映射错误: %+v", params)
			}
			return coreport.MomentsCommentResult{BaseResponse: momentsBase(0), Object: object}, nil
		},
		operate: func(gotContext context.Context, operations []coreport.MomentsOperation) (coreport.MomentsOperateResult, error) {
			requireMomentsContext(t, gotContext)
			if len(operations) != 2 || operations[0].ID != math.MaxUint64 ||
				operations[0].Type != 5 || !bytes.Equal(operations[0].Extend, []byte{251, 255}) ||
				operations[1].ID != 2 || operations[1].Type != 2 {
				t.Fatalf("Operate 参数映射错误: %+v", operations)
			}
			return coreport.MomentsOperateResult{
				BaseResponse: momentsBase(0),
				Count:        momentsPointer(uint32(2)),
				List:         []int32{0, -3},
			}, nil
		},
		sync: func(gotContext context.Context, key []byte) (coreport.MomentsSyncResult, error) {
			requireMomentsContext(t, gotContext)
			if !bytes.Equal(key, []byte{1, 2}) {
				t.Fatalf("Sync key = %v", key)
			}
			key[0] = 99
			return coreport.MomentsSyncResult{
				Objects: []*coreport.MomentsObject{object},
				Operations: []*coreport.MomentsInteraction{{
					ID:      momentsPointer(uint64(9)),
					Operate: momentsPointer(uint32(1)),
					Extend:  &coreport.BufferData{Data: []byte{4, 5}},
				}},
				Unknown: []*coreport.CommandData{{ID: momentsPointer(int32(99))}},
				Key:     syncKey,
				HasMore: true,
			}, nil
		},
		delete: func(gotContext context.Context, id uint64) (coreport.MomentsOperateResult, error) {
			requireMomentsContext(t, gotContext)
			if id != 7 {
				t.Fatalf("Delete id = %d", id)
			}
			return coreport.MomentsOperateResult{
				BaseResponse: momentsBase(0),
				Count:        momentsPointer(uint32(1)),
				List:         []int32{0},
			}, nil
		},
		setPrivacy: func(gotContext context.Context, id uint64, public bool) (coreport.MomentsOperateResult, error) {
			requireMomentsContext(t, gotContext)
			if id == 8 && public {
				return coreport.MomentsOperateResult{
					BaseResponse: momentsBase(0),
					Count:        momentsPointer(uint32(1)),
					List:         []int32{0},
				}, nil
			}
			if id == 9 && !public {
				return coreport.MomentsOperateResult{
					BaseResponse: nil,
					Count:        momentsPointer(uint32(1)),
					List:         []int32{-3},
				}, nil
			}
			t.Fatalf("SetPrivacy 参数错误: id=%d public=%t", id, public)
			return coreport.MomentsOperateResult{}, nil
		},
	}
	service, err := New(Dependencies{Core: core, State: &momentsState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	posted, err := service.Post(ctx, &momentstype.PostParams{
		Content:      "body",
		ClientID:     "client-id",
		Privacy:      2,
		WithUsers:    []string{"u1", "u2"},
		VisibleUsers: []string{"v1"},
		Blacklist:    []string{"b1"},
		AppName:      "app",
		AppID:        "app-id",
		ImagesURL:    "https://example.invalid/1.jpg",
		VideoURL:     "https://example.invalid/v.mp4",
		CoverURL:     "https://example.invalid/c.jpg",
	})
	if err != nil || posted.GetSpamTips() != "spam" {
		t.Fatalf("Post() = (%v, %v)", posted, err)
	}
	assertSampleMomentsObject(t, posted.GetObject())

	commented, err := service.Comment(ctx, &momentstype.CommentParams{
		ID:               math.MaxUint64,
		Username:         "author",
		Type:             2,
		Content:          "reply",
		ClientID:         "comment-client",
		Receiver:         "receiver",
		ReceiverNickname: "昵称",
		ReplyCommentID:   -1,
		ReplyCommentID2:  math.MaxUint64,
		ObjectCreateTime: 1700000123,
	})
	if err != nil {
		t.Fatalf("Comment() error = %v", err)
	}
	assertSampleMomentsObject(t, commented.GetObject())

	operated, err := service.Operate(ctx, []*momentstype.Operation{
		{ID: math.MaxUint64, Type: 5, Extend: []byte{251, 255}},
		{ID: 2, Type: 2},
	})
	if err != nil || operated.GetCount() != 2 || len(operated.GetCodes()) != 2 ||
		operated.GetCodes()[0] != 0 || operated.GetCodes()[1] != -3 {
		t.Fatalf("Operate() = (%v, %v)", operated, err)
	}

	inputKey := []byte{1, 2}
	synced, err := service.Sync(ctx, inputKey)
	if err != nil || !synced.GetHasMore() || !bytes.Equal(synced.GetKey(), []byte{9, 8}) ||
		len(synced.GetObjects()) != 1 || len(synced.GetInteractions()) != 1 ||
		synced.GetInteractions()[0].GetID() != 9 ||
		synced.GetInteractions()[0].GetOperate() != 1 ||
		!bytes.Equal(synced.GetInteractions()[0].GetExtend(), []byte{4, 5}) {
		t.Fatalf("Sync() = (%v, %v)", synced, err)
	}
	assertSampleMomentsObject(t, synced.GetObjects()[0])
	if inputKey[0] != 1 {
		t.Fatal("Sync 修改了调用方传入的游标")
	}
	syncKey[0] = 0
	if synced.GetKey()[0] != 9 {
		t.Fatal("Sync 返回游标与 Core 游标共享底层数据")
	}

	deleted, err := service.Delete(ctx, 7)
	if err != nil || deleted.GetCount() != 1 || len(deleted.GetCodes()) != 1 ||
		deleted.GetCodes()[0] != 0 {
		t.Fatalf("Delete() = (%v, %v)", deleted, err)
	}

	public, err := service.SetPrivacy(ctx, 8, true)
	if err != nil || public.GetCount() != 1 || public.GetCodes()[0] != 0 {
		t.Fatalf("SetPrivacy(true) = (%v, %v)", public, err)
	}
	private, err := service.SetPrivacy(ctx, 9, false)
	if err != nil || private.GetCount() != 1 || private.GetCodes()[0] != -3 {
		t.Fatalf("SetPrivacy(false) = (%v, %v)", private, err)
	}
}

// TestMomentsReadinessAndCancellation 验证依赖、就绪、取消、空上下文与范围边界
func TestMomentsReadinessAndCancellation(t *testing.T) {
	var typedNilCore *momentsCore
	var typedNilState *momentsState
	for _, test := range []struct {
		name string       // 用例名称
		deps Dependencies // 人工依赖
	}{
		{name: "nil Core", deps: Dependencies{State: &momentsState{ready: true}}},
		{name: "typed nil Core", deps: Dependencies{Core: typedNilCore, State: &momentsState{ready: true}}},
		{name: "nil State", deps: Dependencies{Core: &momentsCore{}}},
		{name: "typed nil State", deps: Dependencies{Core: &momentsCore{}, State: typedNilState}},
	} {
		t.Run(test.name, func(t *testing.T) {
			service, err := New(test.deps)
			if service != nil || status.Code(err) != codes.InvalidArgument {
				t.Fatalf("New() = (%v, %v), want InvalidArgument", service, err)
			}
		})
	}

	core := &momentsCore{}
	state := &momentsState{}
	service, err := New(Dependencies{Core: core, State: state})
	if err != nil {
		t.Fatal(err)
	}

	state.ready = false
	for _, call := range momentsCalls(service) {
		t.Run("未就绪-"+call.name, func(t *testing.T) {
			if err := call.invoke(t.Context()); status.Code(err) != codes.FailedPrecondition {
				t.Fatalf("%s(unready) error = %v, want FailedPrecondition", call.name, err)
			}
		})
	}
	if core.calls != 0 {
		t.Fatalf("未就绪时调用了 Core %d 次", core.calls)
	}

	state.ready = true
	canceledContext, cancel := context.WithCancel(t.Context())
	cancel()
	for _, call := range momentsCalls(service) {
		t.Run("已取消-"+call.name, func(t *testing.T) {
			if err := call.invoke(canceledContext); status.Code(err) != codes.Canceled {
				t.Fatalf("%s(canceled) error = %v, want Canceled", call.name, err)
			}
		})
	}
	if core.calls != 0 {
		t.Fatalf("已取消时调用了 Core %d 次", core.calls)
	}

	for _, call := range momentsCalls(service) {
		t.Run("空上下文-"+call.name, func(t *testing.T) {
			if err := call.invoke(nil); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("%s(nil ctx) error = %v, want InvalidArgument", call.name, err)
			}
		})
	}
	if core.calls != 0 {
		t.Fatalf("空上下文时调用了 Core %d 次", core.calls)
	}

	for _, test := range []struct {
		name string       // 用例名称
		call func() error // 朋友圈调用
	}{
		{name: "时间线空参数", call: func() error { _, err := service.Timeline(t.Context(), nil); return err }},
		{name: "用户页空参数", call: func() error { _, err := service.UserPage(t.Context(), nil); return err }},
		{name: "发布空参数", call: func() error { _, err := service.Post(t.Context(), nil); return err }},
		{name: "评论空参数", call: func() error { _, err := service.Comment(t.Context(), nil); return err }},
		{name: "操作空项", call: func() error { _, err := service.Operate(t.Context(), []*momentstype.Operation{nil}); return err }},
		{name: "创建时间过大", call: func() error {
			_, err := service.Comment(t.Context(), &momentstype.CommentParams{ObjectCreateTime: math.MaxInt32 + 1})
			return err
		}},
		{name: "创建时间过小", call: func() error {
			_, err := service.Comment(t.Context(), &momentstype.CommentParams{ObjectCreateTime: math.MinInt32 - 1})
			return err
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("参数错误 = %v, want InvalidArgument", err)
			}
		})
	}
	if core.calls != 0 {
		t.Fatalf("参数校验失败时调用了 Core %d 次", core.calls)
	}
}

// TestMomentsCommentTimeRange 验证 Core 可表达的 int32 创建时间边界原样传递
func TestMomentsCommentTimeRange(t *testing.T) {
	for _, test := range []struct {
		name  string // 用例名称
		value int64  // 创建时间
	}{
		{name: "最小值", value: math.MinInt32},
		{name: "最大值", value: math.MaxInt32},
	} {
		t.Run(test.name, func(t *testing.T) {
			core := &momentsCore{
				comment: func(_ context.Context, params coreport.MomentsCommentParams) (coreport.MomentsCommentResult, error) {
					if int64(params.ObjectCreateTime) != test.value {
						t.Fatalf("ObjectCreateTime = %d, want %d", params.ObjectCreateTime, test.value)
					}
					return coreport.MomentsCommentResult{
						BaseResponse: momentsBase(0),
						Object:       sampleMomentsObject(),
					}, nil
				},
			}
			service, err := New(Dependencies{Core: core, State: &momentsState{ready: true}})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := service.Comment(t.Context(), &momentstype.CommentParams{ObjectCreateTime: test.value}); err != nil {
				t.Fatalf("Comment(%d) error = %v", test.value, err)
			}
		})
	}
}

// TestMomentsRejectsMalformedResults 验证缺失对象、数量不一致与空列表项不会伪装成功
func TestMomentsRejectsMalformedResults(t *testing.T) {
	core := &momentsCore{}
	service, err := New(Dependencies{Core: core, State: &momentsState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string       // 用例名称
		setup func()       // 人工 Core 返回配置
		call  func() error // 朋友圈调用
	}{
		{
			name: "时间线对象数量不一致",
			setup: func() {
				core.timeline = func(context.Context, coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
					return coreport.MomentsTimelineResult{
						BaseResponse: momentsBase(0),
						ObjectCount:  momentsPointer(uint32(2)),
						ObjectList:   []*coreport.MomentsObject{sampleMomentsObject()},
					}, nil
				}
			},
			call: func() error { _, err := service.Timeline(t.Context(), &momentstype.TimelineParams{}); return err },
		},
		{
			name: "时间线广告数量不一致",
			setup: func() {
				core.timeline = func(context.Context, coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
					return coreport.MomentsTimelineResult{
						BaseResponse:   momentsBase(0),
						AdvertiseCount: momentsPointer(uint32(2)),
						AdvertiseList:  []*coreport.MomentsAdvertisement{{}},
					}, nil
				}
			},
			call: func() error { _, err := service.Timeline(t.Context(), &momentstype.TimelineParams{}); return err },
		},
		{
			name: "时间线推荐数量不一致",
			setup: func() {
				core.timeline = func(context.Context, coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
					return coreport.MomentsTimelineResult{
						BaseResponse:   momentsBase(0),
						RecommendCount: momentsPointer(uint32(2)),
						RecommendList:  []*coreport.MomentsRecommendation{{}},
					}, nil
				}
			},
			call: func() error { _, err := service.Timeline(t.Context(), &momentstype.TimelineParams{}); return err },
		},
		{
			name: "时间线删除广告数量不一致",
			setup: func() {
				core.timeline = func(context.Context, coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
					return coreport.MomentsTimelineResult{
						BaseResponse:         momentsBase(0),
						DeleteAdvertiseCount: momentsPointer(uint32(2)),
						DeleteAdvertiseList:  []*coreport.UInt64Value{{Value: 1}},
					}, nil
				}
			},
			call: func() error { _, err := service.Timeline(t.Context(), &momentstype.TimelineParams{}); return err },
		},
		{
			name: "时间线未读数量不一致",
			setup: func() {
				core.timeline = func(context.Context, coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
					return coreport.MomentsTimelineResult{
						BaseResponse: momentsBase(0),
						UnreadCount:  momentsPointer(uint32(2)),
						UnreadList:   []uint64{1},
					}, nil
				}
			},
			call: func() error { _, err := service.Timeline(t.Context(), &momentstype.TimelineParams{}); return err },
		},
		{
			name: "时间线空对象项",
			setup: func() {
				core.timeline = func(context.Context, coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
					return coreport.MomentsTimelineResult{
						BaseResponse: momentsBase(0),
						ObjectList:   []*coreport.MomentsObject{nil},
					}, nil
				}
			},
			call: func() error { _, err := service.Timeline(t.Context(), &momentstype.TimelineParams{}); return err },
		},
		{
			name: "时间线空互动用户",
			setup: func() {
				core.timeline = func(context.Context, coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
					return coreport.MomentsTimelineResult{
						BaseResponse: momentsBase(0),
						ObjectList: []*coreport.MomentsObject{{
							LikeUserList: []*coreport.MomentsObjectCommentInfo{nil},
						}},
					}, nil
				}
			},
			call: func() error { _, err := service.Timeline(t.Context(), &momentstype.TimelineParams{}); return err },
		},
		{
			name: "时间线空缓冲区",
			setup: func() {
				core.timeline = func(context.Context, coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
					return coreport.MomentsTimelineResult{
						BaseResponse: momentsBase(0),
						ObjectList: []*coreport.MomentsObject{{
							BlackList: []*coreport.BufferData{nil},
						}},
					}, nil
				}
			},
			call: func() error { _, err := service.Timeline(t.Context(), &momentstype.TimelineParams{}); return err },
		},
		{
			name: "用户页对象数量不一致",
			setup: func() {
				core.userPage = func(context.Context, coreport.MomentsUserPageParams) (coreport.MomentsUserPageResult, error) {
					return coreport.MomentsUserPageResult{
						BaseResponse: momentsBase(0),
						ObjectCount:  momentsPointer(uint32(1)),
					}, nil
				}
			},
			call: func() error { _, err := service.UserPage(t.Context(), &momentstype.UserPageParams{}); return err },
		},
		{
			name: "详情缺少对象",
			setup: func() {
				core.detail = func(context.Context, uint64) (coreport.MomentsDetailResult, error) {
					return coreport.MomentsDetailResult{BaseResponse: momentsBase(0)}, nil
				}
			},
			call: func() error { _, err := service.Detail(t.Context(), 1); return err },
		},
		{
			name: "发布缺少对象",
			setup: func() {
				core.post = func(context.Context, coreport.MomentsPostParams) (coreport.MomentsPostResult, error) {
					return coreport.MomentsPostResult{BaseResponse: momentsBase(0)}, nil
				}
			},
			call: func() error { _, err := service.Post(t.Context(), &momentstype.PostParams{}); return err },
		},
		{
			name: "评论缺少对象",
			setup: func() {
				core.comment = func(context.Context, coreport.MomentsCommentParams) (coreport.MomentsCommentResult, error) {
					return coreport.MomentsCommentResult{BaseResponse: momentsBase(0)}, nil
				}
			},
			call: func() error { _, err := service.Comment(t.Context(), &momentstype.CommentParams{}); return err },
		},
		{
			name: "操作数量不一致",
			setup: func() {
				core.operate = func(context.Context, []coreport.MomentsOperation) (coreport.MomentsOperateResult, error) {
					return coreport.MomentsOperateResult{
						BaseResponse: momentsBase(0),
						Count:        momentsPointer(uint32(2)),
						List:         []int32{0},
					}, nil
				}
			},
			call: func() error {
				_, err := service.Operate(t.Context(), []*momentstype.Operation{{ID: 1, Type: 1}})
				return err
			},
		},
		{
			name: "同步缺少继续游标",
			setup: func() {
				core.sync = func(context.Context, []byte) (coreport.MomentsSyncResult, error) {
					return coreport.MomentsSyncResult{HasMore: true}, nil
				}
			},
			call: func() error { _, err := service.Sync(t.Context(), nil); return err },
		},
		{
			name: "同步空对象项",
			setup: func() {
				core.sync = func(context.Context, []byte) (coreport.MomentsSyncResult, error) {
					return coreport.MomentsSyncResult{Objects: []*coreport.MomentsObject{nil}}, nil
				}
			},
			call: func() error { _, err := service.Sync(t.Context(), nil); return err },
		},
		{
			name: "同步空互动项",
			setup: func() {
				core.sync = func(context.Context, []byte) (coreport.MomentsSyncResult, error) {
					return coreport.MomentsSyncResult{Operations: []*coreport.MomentsInteraction{nil}}, nil
				}
			},
			call: func() error { _, err := service.Sync(t.Context(), nil); return err },
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			test.setup()
			if err := test.call(); status.Code(err) != codes.Internal {
				t.Fatalf("畸形响应错误 = %v, want Internal", err)
			}
		})
	}
}

// TestMomentsRejectsExplicitBaseFailure 验证各带基础响应的能力拒绝显式非零状态
func TestMomentsRejectsExplicitBaseFailure(t *testing.T) {
	core := &momentsCore{}
	service, err := New(Dependencies{Core: core, State: &momentsState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}
	object := sampleMomentsObject()
	tests := []struct {
		name  string       // 用例名称
		setup func()       // 人工 Core 返回配置
		call  func() error // 朋友圈调用
	}{
		{
			name: "时间线",
			setup: func() {
				core.timeline = func(context.Context, coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
					return coreport.MomentsTimelineResult{BaseResponse: momentsBase(9)}, nil
				}
			},
			call: func() error { _, err := service.Timeline(t.Context(), &momentstype.TimelineParams{}); return err },
		},
		{
			name: "用户页",
			setup: func() {
				core.userPage = func(context.Context, coreport.MomentsUserPageParams) (coreport.MomentsUserPageResult, error) {
					return coreport.MomentsUserPageResult{BaseResponse: momentsBase(9)}, nil
				}
			},
			call: func() error { _, err := service.UserPage(t.Context(), &momentstype.UserPageParams{}); return err },
		},
		{
			name: "详情",
			setup: func() {
				core.detail = func(context.Context, uint64) (coreport.MomentsDetailResult, error) {
					return coreport.MomentsDetailResult{BaseResponse: momentsBase(9), Object: object}, nil
				}
			},
			call: func() error { _, err := service.Detail(t.Context(), 1); return err },
		},
		{
			name: "发布",
			setup: func() {
				core.post = func(context.Context, coreport.MomentsPostParams) (coreport.MomentsPostResult, error) {
					return coreport.MomentsPostResult{BaseResponse: momentsBase(9), Object: object}, nil
				}
			},
			call: func() error { _, err := service.Post(t.Context(), &momentstype.PostParams{}); return err },
		},
		{
			name: "评论",
			setup: func() {
				core.comment = func(context.Context, coreport.MomentsCommentParams) (coreport.MomentsCommentResult, error) {
					return coreport.MomentsCommentResult{BaseResponse: momentsBase(9), Object: object}, nil
				}
			},
			call: func() error { _, err := service.Comment(t.Context(), &momentstype.CommentParams{}); return err },
		},
		{
			name: "操作",
			setup: func() {
				core.operate = func(context.Context, []coreport.MomentsOperation) (coreport.MomentsOperateResult, error) {
					return coreport.MomentsOperateResult{BaseResponse: momentsBase(9)}, nil
				}
			},
			call: func() error {
				_, err := service.Operate(t.Context(), []*momentstype.Operation{{ID: 1, Type: 1}})
				return err
			},
		},
		{
			name: "删除",
			setup: func() {
				core.delete = func(context.Context, uint64) (coreport.MomentsOperateResult, error) {
					return coreport.MomentsOperateResult{BaseResponse: momentsBase(9)}, nil
				}
			},
			call: func() error { _, err := service.Delete(t.Context(), 1); return err },
		},
		{
			name: "隐私",
			setup: func() {
				core.setPrivacy = func(context.Context, uint64, bool) (coreport.MomentsOperateResult, error) {
					return coreport.MomentsOperateResult{BaseResponse: momentsBase(9)}, nil
				}
			},
			call: func() error { _, err := service.SetPrivacy(t.Context(), 1, true); return err },
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			test.setup()
			if err := test.call(); status.Code(err) != codes.Unknown {
				t.Fatalf("基础失败错误 = %v, want Unknown", err)
			}
		})
	}
}

// TestMomentsDelegatesCoreErrors 验证 Core 错误分类与全部方法的错误转换
func TestMomentsDelegatesCoreErrors(t *testing.T) {
	core := &momentsCore{}
	service, err := New(Dependencies{Core: core, State: &momentsState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string     // 用例名称
		err   error      // 人工 Core 错误
		code  codes.Code // 期望状态码
		exact bool       // 是否检查原始消息
	}{
		{name: "Core 取消", err: &coreport.Error{Kind: coreport.ErrorCanceled}, code: codes.Canceled},
		{name: "Core 超时", err: &coreport.Error{Kind: coreport.ErrorDeadline}, code: codes.DeadlineExceeded},
		{name: "Core 传输", err: &coreport.Error{Kind: coreport.ErrorTransport}, code: codes.Unavailable},
		{name: "Core 认证", err: &coreport.Error{Kind: coreport.ErrorUnauthorized}, code: codes.Unauthenticated},
		{name: "Core 未就绪", err: &coreport.Error{Kind: coreport.ErrorNotReady}, code: codes.FailedPrecondition},
		{name: "Core 参数", err: &coreport.Error{Kind: coreport.ErrorInvalidArgument}, code: codes.InvalidArgument},
		{name: "Core 业务", err: &coreport.Error{Kind: coreport.ErrorBusiness}, code: codes.Unknown},
		{name: "Core 畸形响应", err: &coreport.Error{Kind: coreport.ErrorMalformedResponse}, code: codes.Internal},
		{name: "Core 不支持", err: &coreport.Error{Kind: coreport.ErrorUnsupported}, code: codes.Unimplemented},
		{name: "上下文取消", err: context.Canceled, code: codes.Canceled},
		{name: "上下文超时", err: context.DeadlineExceeded, code: codes.DeadlineExceeded},
		{name: "未知错误", err: errors.New("transport"), code: codes.Internal},
		{name: "已有 gRPC 状态", err: status.Error(codes.PermissionDenied, "拒绝"), code: codes.PermissionDenied, exact: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			core.failure = test.err
			_, err := service.Timeline(t.Context(), &momentstype.TimelineParams{})
			if status.Code(err) != test.code {
				t.Fatalf("Timeline() error = %v, want %v", err, test.code)
			}
			if test.exact && status.Convert(err).Message() != "拒绝" {
				t.Fatalf("gRPC 状态消息未保留: %v", err)
			}
		})
	}

	core.failure = &coreport.Error{Kind: coreport.ErrorTransport}
	core.calls = 0
	for _, call := range momentsCalls(service) {
		t.Run("方法错误透传-"+call.name, func(t *testing.T) {
			if err := call.invoke(t.Context()); status.Code(err) != codes.Unavailable {
				t.Fatalf("%s(error) = %v, want Unavailable", call.name, err)
			}
		})
	}
	if core.calls != 9 {
		t.Fatalf("错误透传调用 Core 次数 = %d, want 9", core.calls)
	}
}

// TestMomentsDelegatesBusinessValidation 验证普通业务参数由 Core 判断并原值传递
func TestMomentsDelegatesBusinessValidation(t *testing.T) {
	core := &momentsCore{}
	service, err := New(Dependencies{Core: core, State: &momentsState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}
	businessError := &coreport.Error{Kind: coreport.ErrorBusiness}

	tests := []struct {
		name string       // 用例名称
		call func() error // 朋友圈调用
	}{
		{
			name: "发布业务参数",
			call: func() error {
				core.post = func(_ context.Context, params coreport.MomentsPostParams) (coreport.MomentsPostResult, error) {
					if params.Privacy != 99 || params.Content != "" || params.WithUsers != nil {
						t.Fatalf("Post 业务参数被宿主改写: %+v", params)
					}
					return coreport.MomentsPostResult{}, businessError
				}
				_, err := service.Post(t.Context(), &momentstype.PostParams{Privacy: 99})
				return err
			},
		},
		{
			name: "评论业务参数",
			call: func() error {
				core.comment = func(_ context.Context, params coreport.MomentsCommentParams) (coreport.MomentsCommentResult, error) {
					if params.ID != 0 || params.Username != "" || params.Type != 99 ||
						params.ReplyCommentID != -1 || params.ObjectCreateTime != -1 {
						t.Fatalf("Comment 业务参数被宿主改写: %+v", params)
					}
					return coreport.MomentsCommentResult{}, businessError
				}
				_, err := service.Comment(t.Context(), &momentstype.CommentParams{
					Type: 99, ReplyCommentID: -1, ObjectCreateTime: -1,
				})
				return err
			},
		},
		{
			name: "操作业务参数",
			call: func() error {
				core.operate = func(_ context.Context, operations []coreport.MomentsOperation) (coreport.MomentsOperateResult, error) {
					if len(operations) != 1 || operations[0].ID != 0 || operations[0].Type != 99 {
						t.Fatalf("Operate 业务参数被宿主改写: %+v", operations)
					}
					return coreport.MomentsOperateResult{}, businessError
				}
				_, err := service.Operate(t.Context(), []*momentstype.Operation{{Type: 99}})
				return err
			},
		},
		{
			name: "详情零标识",
			call: func() error {
				core.detail = func(_ context.Context, id uint64) (coreport.MomentsDetailResult, error) {
					if id != 0 {
						t.Fatalf("Detail id = %d", id)
					}
					return coreport.MomentsDetailResult{}, businessError
				}
				_, err := service.Detail(t.Context(), 0)
				return err
			},
		},
		{
			name: "删除零标识",
			call: func() error {
				core.delete = func(_ context.Context, id uint64) (coreport.MomentsOperateResult, error) {
					if id != 0 {
						t.Fatalf("Delete id = %d", id)
					}
					return coreport.MomentsOperateResult{}, businessError
				}
				_, err := service.Delete(t.Context(), 0)
				return err
			},
		},
		{
			name: "隐私零标识",
			call: func() error {
				core.setPrivacy = func(_ context.Context, id uint64, public bool) (coreport.MomentsOperateResult, error) {
					if id != 0 || public {
						t.Fatalf("SetPrivacy args = %d %t", id, public)
					}
					return coreport.MomentsOperateResult{}, businessError
				}
				_, err := service.SetPrivacy(t.Context(), 0, false)
				return err
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); status.Code(err) != codes.Unknown {
				t.Fatalf("Core 业务错误未透传: %v", err)
			}
		})
	}
}

type momentsCall struct {
	name   string                      // 用例名称
	invoke func(context.Context) error // 朋友圈调用
}

// momentsCalls 返回全部朋友圈入口，用于统一验证就绪和错误路径
func momentsCalls(service *Service) []momentsCall {
	return []momentsCall{
		{name: "Timeline", invoke: func(ctx context.Context) error {
			_, err := service.Timeline(ctx, &momentstype.TimelineParams{})
			return err
		}},
		{name: "UserPage", invoke: func(ctx context.Context) error {
			_, err := service.UserPage(ctx, &momentstype.UserPageParams{})
			return err
		}},
		{name: "Detail", invoke: func(ctx context.Context) error {
			_, err := service.Detail(ctx, 1)
			return err
		}},
		{name: "Post", invoke: func(ctx context.Context) error {
			_, err := service.Post(ctx, &momentstype.PostParams{})
			return err
		}},
		{name: "Comment", invoke: func(ctx context.Context) error {
			_, err := service.Comment(ctx, &momentstype.CommentParams{})
			return err
		}},
		{name: "Operate", invoke: func(ctx context.Context) error {
			_, err := service.Operate(ctx, nil)
			return err
		}},
		{name: "Sync", invoke: func(ctx context.Context) error {
			_, err := service.Sync(ctx, nil)
			return err
		}},
		{name: "Delete", invoke: func(ctx context.Context) error {
			_, err := service.Delete(ctx, 1)
			return err
		}},
		{name: "SetPrivacy", invoke: func(ctx context.Context) error {
			_, err := service.SetPrivacy(ctx, 1, false)
			return err
		}},
	}
}

type momentsCore struct {
	coreport.Moments
	calls      int
	failure    error
	timeline   func(context.Context, coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error)
	userPage   func(context.Context, coreport.MomentsUserPageParams) (coreport.MomentsUserPageResult, error)
	detail     func(context.Context, uint64) (coreport.MomentsDetailResult, error)
	post       func(context.Context, coreport.MomentsPostParams) (coreport.MomentsPostResult, error)
	comment    func(context.Context, coreport.MomentsCommentParams) (coreport.MomentsCommentResult, error)
	operate    func(context.Context, []coreport.MomentsOperation) (coreport.MomentsOperateResult, error)
	sync       func(context.Context, []byte) (coreport.MomentsSyncResult, error)
	delete     func(context.Context, uint64) (coreport.MomentsOperateResult, error)
	setPrivacy func(context.Context, uint64, bool) (coreport.MomentsOperateResult, error)
}

// Timeline 返回配置的人工时间线结果
func (core *momentsCore) Timeline(ctx context.Context, params coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
	core.calls++
	if core.timeline != nil {
		return core.timeline(ctx, params)
	}
	return coreport.MomentsTimelineResult{}, core.failure
}

// UserPage 返回配置的人工用户页结果
func (core *momentsCore) UserPage(ctx context.Context, params coreport.MomentsUserPageParams) (coreport.MomentsUserPageResult, error) {
	core.calls++
	if core.userPage != nil {
		return core.userPage(ctx, params)
	}
	return coreport.MomentsUserPageResult{}, core.failure
}

// Detail 返回配置的人工朋友圈详情
func (core *momentsCore) Detail(ctx context.Context, id uint64) (coreport.MomentsDetailResult, error) {
	core.calls++
	if core.detail != nil {
		return core.detail(ctx, id)
	}
	return coreport.MomentsDetailResult{}, core.failure
}

// Post 返回配置的人工朋友圈发布结果
func (core *momentsCore) Post(ctx context.Context, params coreport.MomentsPostParams) (coreport.MomentsPostResult, error) {
	core.calls++
	if core.post != nil {
		return core.post(ctx, params)
	}
	return coreport.MomentsPostResult{}, core.failure
}

// Comment 返回配置的人工朋友圈评论结果
func (core *momentsCore) Comment(ctx context.Context, params coreport.MomentsCommentParams) (coreport.MomentsCommentResult, error) {
	core.calls++
	if core.comment != nil {
		return core.comment(ctx, params)
	}
	return coreport.MomentsCommentResult{}, core.failure
}

// Operate 返回配置的人工朋友圈操作结果
func (core *momentsCore) Operate(ctx context.Context, operations []coreport.MomentsOperation) (coreport.MomentsOperateResult, error) {
	core.calls++
	if core.operate != nil {
		return core.operate(ctx, operations)
	}
	return coreport.MomentsOperateResult{}, core.failure
}

// Sync 返回配置的人工朋友圈同步页
func (core *momentsCore) Sync(ctx context.Context, key []byte) (coreport.MomentsSyncResult, error) {
	core.calls++
	if core.sync != nil {
		return core.sync(ctx, key)
	}
	return coreport.MomentsSyncResult{}, core.failure
}

// Delete 返回配置的人工朋友圈删除结果
func (core *momentsCore) Delete(ctx context.Context, id uint64) (coreport.MomentsOperateResult, error) {
	core.calls++
	if core.delete != nil {
		return core.delete(ctx, id)
	}
	return coreport.MomentsOperateResult{}, core.failure
}

// SetPrivacy 返回配置的人工朋友圈隐私设置结果
func (core *momentsCore) SetPrivacy(ctx context.Context, id uint64, public bool) (coreport.MomentsOperateResult, error) {
	core.calls++
	if core.setPrivacy != nil {
		return core.setPrivacy(ctx, id, public)
	}
	return coreport.MomentsOperateResult{}, core.failure
}

type momentsState struct {
	ready bool
}

// Account 返回人工运行账号
func (*momentsState) Account() (*contacttype.Contact, error) {
	return &contacttype.Contact{Username: "self"}, nil
}

// Ready 返回当前测试指定的业务状态
func (state *momentsState) Ready() bool { return state.ready }

// momentsBase 创建基础朋友圈响应
func momentsBase(code int32) *coreport.BaseResponseData {
	return &coreport.BaseResponseData{Code: momentsPointer(code)}
}

// momentsPointer 创建任意字段值的指针
func momentsPointer[T any](value T) *T { return &value }

// requireMomentsContext 验证业务上下文原样到达 Core
func requireMomentsContext(t *testing.T, ctx context.Context) {
	t.Helper()
	if ctx == nil || ctx.Value(momentsContextKey{}) != "ctx" {
		t.Fatalf("上下文未原样传递到 Core: %v", ctx)
	}
}

// sampleMomentsObject 创建覆盖全部 Core 字段的人工朋友圈对象
func sampleMomentsObject() *coreport.MomentsObject {
	return &coreport.MomentsObject{
		ID:                momentsPointer(uint64(math.MaxUint64)),
		Username:          momentsPointer("alice"),
		Nickname:          momentsPointer("Alice"),
		CreateTime:        momentsPointer(uint32(1700000000)),
		ObjectDescription: &coreport.TextBufferData{Size: momentsPointer(uint32(6)), Value: momentsPointer("<xml/>")},
		LikeFlag:          momentsPointer(uint32(1)),
		LikeCount:         momentsPointer(uint32(1)),
		LikeUserCount:     momentsPointer(uint32(1)),
		LikeUserList: []*coreport.MomentsObjectCommentInfo{{
			Username: momentsPointer("liker"),
			Nickname: momentsPointer("Liker"),
			Source:   momentsPointer(uint32(2)),
			Type:     momentsPointer(uint32(3)),
		}},
		CommentCount:     momentsPointer(uint32(1)),
		CommentUserCount: momentsPointer(uint32(1)),
		CommentUserList: []*coreport.MomentsObjectCommentInfo{{
			Username:        momentsPointer("commenter"),
			Nickname:        momentsPointer("Commenter"),
			Source:          momentsPointer(uint32(4)),
			Type:            momentsPointer(uint32(5)),
			Content:         momentsPointer("hi"),
			CreateTime:      momentsPointer(uint32(1700000001)),
			CommentID:       momentsPointer(int32(-1)),
			ReplyCommentID:  momentsPointer(int32(12)),
			ReplyUsername:   momentsPointer("liker"),
			IsNotRichText:   momentsPointer(uint32(1)),
			ReplyCommentID2: momentsPointer(uint64(math.MaxUint64)),
			CommentID2:      momentsPointer(uint64(99)),
			DeleteFlag:      momentsPointer(uint32(0)),
			CommentFlag:     momentsPointer(uint32(6)),
		}},
		WithCount:     momentsPointer(uint32(1)),
		WithUserCount: momentsPointer(uint32(1)),
		WithUserList: []*coreport.MomentsObjectCommentInfo{{
			Username: momentsPointer("bob"),
			Nickname: momentsPointer("Bob"),
			Source:   momentsPointer(uint32(7)),
			Type:     momentsPointer(uint32(8)),
		}},
		ExtendFlag:     momentsPointer(uint32(9)),
		NoChange:       momentsPointer(uint32(0)),
		ChatroomCount:  momentsPointer(uint32(2)),
		ChatroomList:   []*coreport.UInt64Value{{Value: 10}, {Value: 11}},
		IsNotRichText:  momentsPointer(uint32(0)),
		ReferUsername:  momentsPointer("refer"),
		ReferID:        momentsPointer(uint64(12)),
		BlackListCount: momentsPointer(uint32(1)),
		BlackList: []*coreport.BufferData{
			{Size: momentsPointer(uint32(2)), Data: []byte("bl")},
		},
		DeleteFlag:        momentsPointer(uint32(0)),
		ChatroomUserCount: momentsPointer(uint32(1)),
		ChatroomUser:      []*coreport.BufferData{{Data: []byte("cu")}},
		ObjectOperation:   []*coreport.BufferData{{Data: []byte("op")}},
		RedEnvelops: &coreport.MomentsObjectRedEnvelops{
			RewardCount:    momentsPointer(uint32(3)),
			RewardUserList: []byte("rw"),
			ReportID:       momentsPointer(uint32(4)),
			ReportKey:      momentsPointer(uint32(5)),
			ResourceID:     momentsPointer(uint32(6)),
		},
		AppInfo: &coreport.MomentsObjectAppInfo{
			MapPOIID:    momentsPointer("poi"),
			AppID:       momentsPointer(uint32(7)),
			Username:    momentsPointer("app-user"),
			RedirectURL: momentsPointer("https://example.invalid/app"),
			ShowType:    momentsPointer(uint32(1)),
			RScore:      momentsPointer(uint32(2)),
		},
	}
}

// assertSampleMomentsObject 验证完整朋友圈对象字段映射
func assertSampleMomentsObject(t *testing.T, object *momentstype.Object) {
	t.Helper()
	if object == nil || object.GetID() != math.MaxUint64 || object.GetUsername() != "alice" ||
		object.GetNickname() != "Alice" || object.GetCreateTime() != 1700000000 ||
		object.GetDescriptionXML() != "<xml/>" || object.GetLikeFlag() != 1 ||
		object.GetLikeCount() != 1 || object.GetLikeUserCount() != 1 ||
		object.GetCommentCount() != 1 || object.GetCommentUserCount() != 1 ||
		object.GetWithCount() != 1 || object.GetWithUserCount() != 1 ||
		object.GetExtendFlag() != 9 || object.GetNoChange() != 0 ||
		object.GetChatroomCount() != 2 || len(object.GetChatroomList()) != 2 ||
		object.GetChatroomList()[0] != 10 || object.GetChatroomList()[1] != 11 ||
		object.GetIsNotRichText() != 0 || object.GetReferUsername() != "refer" ||
		object.GetReferID() != 12 || object.GetBlackListCount() != 1 ||
		object.GetDeleteFlag() != 0 || object.GetChatroomUserCount() != 1 {
		t.Fatalf("朋友圈对象基础字段映射错误: %+v", object)
	}
	if len(object.GetLikeUsers()) != 1 || object.GetLikeUsers()[0].GetUsername() != "liker" ||
		object.GetLikeUsers()[0].GetNickname() != "Liker" ||
		object.GetLikeUsers()[0].GetSource() != 2 || object.GetLikeUsers()[0].GetType() != 3 {
		t.Fatalf("朋友圈点赞用户映射错误: %+v", object.GetLikeUsers())
	}
	if len(object.GetComments()) != 1 {
		t.Fatalf("朋友圈评论数量 = %d", len(object.GetComments()))
	}
	comment := object.GetComments()[0]
	if comment.GetUsername() != "commenter" || comment.GetNickname() != "Commenter" ||
		comment.GetSource() != 4 || comment.GetType() != 5 || comment.GetContent() != "hi" ||
		comment.GetCreateTime() != 1700000001 || comment.GetCommentID() != -1 ||
		comment.GetReplyCommentID() != 12 || comment.GetReplyUsername() != "liker" ||
		comment.GetIsNotRichText() != 1 || comment.GetReplyCommentID2() != math.MaxUint64 ||
		comment.GetCommentID2() != 99 || comment.GetDeleteFlag() != 0 || comment.GetCommentFlag() != 6 {
		t.Fatalf("朋友圈评论映射错误: %+v", comment)
	}
	if len(object.GetWithUsers()) != 1 || object.GetWithUsers()[0].GetUsername() != "bob" ||
		object.GetWithUsers()[0].GetNickname() != "Bob" ||
		object.GetWithUsers()[0].GetSource() != 7 || object.GetWithUsers()[0].GetType() != 8 {
		t.Fatalf("朋友圈关联用户映射错误: %+v", object.GetWithUsers())
	}
	if len(object.GetBlackList()) != 1 || string(object.GetBlackList()[0]) != "bl" ||
		len(object.GetChatroomUsers()) != 1 || string(object.GetChatroomUsers()[0]) != "cu" ||
		len(object.GetOperations()) != 1 || string(object.GetOperations()[0]) != "op" {
		t.Fatalf("朋友圈缓冲区映射错误: %+v", object)
	}
	redEnvelops := object.GetRedEnvelops()
	if redEnvelops == nil || redEnvelops.GetRewardCount() != 3 ||
		string(redEnvelops.GetRewardUserList()) != "rw" || redEnvelops.GetReportID() != 4 ||
		redEnvelops.GetReportKey() != 5 || redEnvelops.GetResourceID() != 6 {
		t.Fatalf("朋友圈红包映射错误: %+v", redEnvelops)
	}
	appInfo := object.GetAppInfo()
	if appInfo == nil || appInfo.GetMapPoiID() != "poi" || appInfo.GetAppID() != 7 ||
		appInfo.GetUsername() != "app-user" || appInfo.GetRedirectURL() != "https://example.invalid/app" ||
		appInfo.GetShowType() != 1 || appInfo.GetRScore() != 2 {
		t.Fatalf("朋友圈应用信息映射错误: %+v", appInfo)
	}
}

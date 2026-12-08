package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
)

// prepareCaches 只加载各自账号的文件，成员名单留给群宿主按需查询
func (app *application) prepareCaches(ctx context.Context, account *contacttype.Contact) error {
	username := account.GetUsername()
	if !app.contactFileReady {
		if err := app.contacts.SetAccount(username); err != nil {
			return err
		}
		if err := app.members.SetAccount(username); err != nil {
			return err
		}
		if err := app.loadCache(ctx, app.paths.Contacts, app.contacts.Load); err != nil {
			return err
		}
		app.contactFileReady = true
	}
	if !app.contacts.Loaded() {
		if err := app.refreshContacts(ctx, username); err != nil {
			return err
		}
	}
	if _, err := app.contacts.Apply(account); err != nil {
		return err
	}
	if !app.memberFileReady {
		if err := app.loadCache(ctx, app.paths.Members, app.members.Load); err != nil {
			return err
		}
		app.memberFileReady = true
		app.startSaving()
	}
	return nil
}

// loadCache 只重建缺失、损坏和账号不符的文件，不覆盖暂时读不到的文件
func (app *application) loadCache(ctx context.Context, path string, load func(context.Context, string) error) error {
	err := load(ctx, path)
	switch {
	case err == nil, errors.Is(err, fs.ErrNotExist):
		return nil
	case errors.Is(err, cache.ErrAccountMismatch), errors.Is(err, cache.ErrFileFormat):
		app.logger.WarnContext(ctx, "缓存文件不可用，将按当前账号重建", "path", path)
		return nil
	default:
		return err
	}
}

// refreshContacts 按完整清单逐项确认详情，全部成功才开放联系人缓存
func (app *application) refreshContacts(ctx context.Context, account string) error {
	usernames, err := app.dependencies.Contact.List(ctx)
	if err != nil {
		return fmt.Errorf("查询 Core 联系人清单: %w", err)
	}
	if slices.Contains(usernames, "") {
		return errors.New("Core 联系人清单含空 username")
	}
	seen := make(map[string]struct{}, len(usernames))
	confirmed := 0
	rejected := 0
	for _, username := range usernames {
		if err := ctx.Err(); err != nil {
			return err
		}
		if username == account {
			continue
		}
		if _, exists := seen[username]; exists {
			continue
		}
		seen[username] = struct{}{}
		result, err := app.dependencies.Contact.Detail(ctx, []string{username})
		if err != nil {
			return fmt.Errorf("查询联系人详情: %w", err)
		}
		data, err := checkedContact(result, username)
		if err != nil {
			// Core 明确拒绝单条联系人时只跳过该条，不让一条失效资料阻塞整个缓存
			if errors.Is(err, errContactDetailRejected) {
				rejected++
				app.logger.WarnContext(ctx, "跳过详情被拒绝的联系人", "username", username, "error", err)
				continue
			}
			return err
		}
		contact, err := cache.ContactFromCore(*data)
		if err != nil {
			return err
		}
		if _, err := app.contacts.Apply(contact); err != nil {
			return err
		}
		confirmed++
	}
	// Core 清单里的联系人全部被拒绝时不开放缓存，避免带病就绪
	if confirmed == 0 && rejected > 0 {
		return errors.New("Core 联系人详情全部失败")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	app.contacts.SetLoaded(true)
	if rejected > 0 {
		app.logger.WarnContext(ctx, "联系人缓存已加载，部分联系人被跳过", "confirmed", confirmed, "skipped", rejected)
	}
	return nil
}

// errContactDetailRejected 表示 Core 在整体成功响应中明确拒绝了单个联系人的详情
var errContactDetailRejected = errors.New("联系人详情被 Core 拒绝")

// checkedContact 核对单个请求对应的身份、外层状态及逐项结果
func checkedContact(result coreport.ContactQueryResult, username string) (*coreport.ContactData, error) {
	if result.Raw == nil {
		return nil, errors.New("Core 联系人详情缺少响应")
	}
	if base := result.Raw.BaseResponse; base != nil && (base.Code == nil || *base.Code != 0) {
		return nil, errors.New("Core 联系人详情业务状态无效")
	}
	// Items 是明确的逐项投影，单条请求只能有一项；非零逐项状态单独分类为可跳过
	if len(result.Items) > 0 {
		if len(result.Items) != 1 {
			return nil, errors.New("Core 联系人详情结果不唯一")
		}
		item := result.Items[0]
		if item.Contact == nil || item.Contact.Username != username || item.Result.Username != username {
			return nil, errors.New("Core 返回的联系人与请求不匹配")
		}
		if item.Result.Code != 0 {
			return nil, fmt.Errorf("%w: %d", errContactDetailRejected, item.Result.Code)
		}
		return item.Contact, nil
	}
	// 旧数组投影中，状态码数量不符属于响应格式错误，不能按单条拒绝跳过
	if len(result.Codes) > 1 {
		return nil, errors.New("Core 联系人详情逐项状态数量无效")
	}
	if len(result.Codes) == 1 && result.Codes[0] != 0 {
		return nil, fmt.Errorf("%w: %d", errContactDetailRejected, result.Codes[0])
	}
	if len(result.Codes) == 1 && len(result.Contacts) == 1 && result.Contacts[0].Username == username {
		return &result.Contacts[0], nil
	}
	return nil, errors.New("Core 未返回身份和状态均可确认的唯一联系人详情")
}

// bindOwner 每轮准备时只解析尚未绑定的管理员，不记录选择器或查询响应
func (app *application) bindOwner(ctx context.Context) {
	if app.state.Username() != "" {
		return
	}
	if app.config.Owner == "" {
		app.logger.InfoContext(ctx, "未配置管理员，管理命令保持禁用")
		return
	}
	owner, err := app.contacts.Resolve(ctx, app.config.Owner)
	if err != nil {
		app.logger.WarnContext(ctx, "管理员选择器无法唯一解析，管理命令保持禁用")
		return
	}
	app.state.bindOwner(owner.GetUsername())
}

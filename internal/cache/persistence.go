package cache

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	"google.golang.org/protobuf/encoding/protojson"
)

const (
	// fileFormat 是联系人和成员缓存文件共用的 JSON schema 版本
	fileFormat = 1
)

type contactsFile struct {
	Format   int               `json:"format"`   // 文件格式编号
	Account  string            `json:"account"`  // 文件所属账号
	Loaded   bool              `json:"loaded"`   // 联系人必要资料是否已加载
	Contacts []json.RawMessage `json:"contacts"` // protojson 编码的联系人资料
}

type membersFile struct {
	Format  int        `json:"format"`  // 文件格式编号
	Account string     `json:"account"` // 文件所属账号
	Rooms   []roomFile `json:"rooms"`   // 按群 username 排序的成员资料
}

type roomFile struct {
	Username string            `json:"username"` // 群 username
	Loaded   bool              `json:"loaded"`   // 完整名单是否已经加载
	Members  []json.RawMessage `json:"members"`  // protojson 编码的群成员资料
}

// Load 读取并整体校验联系人文件，成功后才安装资料
func (cache *ContactCache) Load(ctx context.Context, path string) error {
	if err := checkLoadArgs(ctx, path); err != nil {
		return err
	}

	cache.mu.RLock()
	account := cache.account
	cache.mu.RUnlock()
	if account == "" {
		return fmt.Errorf("加载联系人缓存: %w: 账号尚未绑定", ErrInvalidKey)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取联系人缓存 %q: %w", path, err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("读取联系人缓存 %q: %w", path, err)
	}

	var document contactsFile
	if err := decodeStrictJSON(data, &document); err != nil {
		return fileFormatError(path, err)
	}
	if document.Format != fileFormat {
		return fileFormatError(path, fmt.Errorf("不支持的格式版本 %d", document.Format))
	}
	if document.Contacts == nil {
		return fileFormatError(path, errors.New("contacts 必须为数组"))
	}
	if document.Account != account {
		return fmt.Errorf("读取联系人缓存 %q: %w: 文件账号 %q，当前账号 %q", path, ErrAccountMismatch, document.Account, account)
	}

	records := make(map[string]*contacttype.Contact, len(document.Contacts))
	for index, raw := range document.Contacts {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("读取联系人缓存 %q: %w", path, err)
		}
		contact := new(contacttype.Contact)
		if err := (protojson.UnmarshalOptions{DiscardUnknown: false}).Unmarshal(raw, contact); err != nil {
			return fileFormatError(path, fmt.Errorf("contacts[%d]: %w", index, err))
		}
		username := contact.GetUsername()
		if username == "" {
			return fileFormatError(path, fmt.Errorf("contacts[%d] 缺少 username", index))
		}
		if err := validateContact(contact); err != nil {
			return fileFormatError(path, fmt.Errorf("contacts[%d]: %w", index, err))
		}
		if _, exists := records[username]; exists {
			return fileFormatError(path, fmt.Errorf("contacts[%d] username %q 重复", index, username))
		}
		records[username] = contact
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.account != account {
		return fmt.Errorf("安装联系人缓存 %q: %w", path, ErrAccountMismatch)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("安装联系人缓存 %q: %w", path, err)
	}
	cache.records = records
	cache.loaded = document.Loaded
	return nil
}

// Save 将联系人缓存快照写入同目录临时文件后替换目标文件
func (cache *ContactCache) Save(ctx context.Context, path string) error {
	if err := checkSaveArgs(ctx, path); err != nil {
		return err
	}

	cache.mu.RLock()
	if cache.account == "" {
		cache.mu.RUnlock()
		return fmt.Errorf("保存联系人缓存: %w: 账号尚未绑定", ErrInvalidKey)
	}
	document := contactsFile{
		Format:   fileFormat,
		Account:  cache.account,
		Loaded:   cache.loaded,
		Contacts: make([]json.RawMessage, 0, len(cache.records)),
	}
	contacts := make([]*contacttype.Contact, 0, len(cache.records))
	for _, contact := range cache.records {
		contacts = append(contacts, cloneContact(contact))
	}
	cache.mu.RUnlock()
	sort.Slice(contacts, func(left, right int) bool {
		return contacts[left].GetUsername() < contacts[right].GetUsername()
	})

	for _, contact := range contacts {
		raw, err := (protojson.MarshalOptions{UseProtoNames: true}).Marshal(contact)
		if err != nil {
			return fmt.Errorf("编码联系人缓存 %q: %w", path, err)
		}
		document.Contacts = append(document.Contacts, raw)
	}
	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return fmt.Errorf("编码联系人缓存 %q: %w", path, err)
	}
	return writeCacheFile(ctx, path, data)
}

// Load 读取并整体校验群成员文件，成功后才安装所有群资料
func (cache *MemberCache) Load(ctx context.Context, path string) error {
	if err := checkLoadArgs(ctx, path); err != nil {
		return err
	}

	cache.mu.RLock()
	account := cache.account
	cache.mu.RUnlock()
	if account == "" {
		return fmt.Errorf("加载成员缓存: %w: 账号尚未绑定", ErrInvalidKey)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取成员缓存 %q: %w", path, err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("读取成员缓存 %q: %w", path, err)
	}

	var document membersFile
	if err := decodeStrictJSON(data, &document); err != nil {
		return fileFormatError(path, err)
	}
	if document.Format != fileFormat {
		return fileFormatError(path, fmt.Errorf("不支持的格式版本 %d", document.Format))
	}
	if document.Rooms == nil {
		return fileFormatError(path, errors.New("rooms 必须为数组"))
	}
	if document.Account != account {
		return fmt.Errorf("读取成员缓存 %q: %w: 文件账号 %q，当前账号 %q", path, ErrAccountMismatch, document.Account, account)
	}

	rooms := make(map[string]map[string]*chatroomtype.Member, len(document.Rooms))
	loaded := make(map[string]bool, len(document.Rooms))
	for roomIndex, room := range document.Rooms {
		if room.Username == "" {
			return fileFormatError(path, fmt.Errorf("rooms[%d] 缺少 username", roomIndex))
		}
		if _, exists := rooms[room.Username]; exists {
			return fileFormatError(path, fmt.Errorf("rooms[%d] username %q 重复", roomIndex, room.Username))
		}
		if room.Members == nil {
			return fileFormatError(path, fmt.Errorf("rooms[%d].members 必须为数组", roomIndex))
		}
		members := make(map[string]*chatroomtype.Member, len(room.Members))
		for memberIndex, raw := range room.Members {
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("读取成员缓存 %q: %w", path, err)
			}
			member := new(chatroomtype.Member)
			if err := (protojson.UnmarshalOptions{DiscardUnknown: false}).Unmarshal(raw, member); err != nil {
				return fileFormatError(path, fmt.Errorf("rooms[%d].members[%d]: %w", roomIndex, memberIndex, err))
			}
			username := member.GetUsername()
			if username == "" || member.GetChatroom() != room.Username {
				return fileFormatError(path, fmt.Errorf("rooms[%d].members[%d] 身份与外层群不一致", roomIndex, memberIndex))
			}
			if _, exists := members[username]; exists {
				return fileFormatError(path, fmt.Errorf("rooms[%d].members[%d] username %q 重复", roomIndex, memberIndex, username))
			}
			members[username] = member
		}
		rooms[room.Username] = members
		loaded[room.Username] = room.Loaded
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.account != account {
		return fmt.Errorf("安装成员缓存 %q: %w", path, ErrAccountMismatch)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("安装成员缓存 %q: %w", path, err)
	}
	cache.rooms = rooms
	cache.loaded = loaded
	return nil
}

// Save 将群成员缓存快照写入同目录临时文件后替换目标文件
func (cache *MemberCache) Save(ctx context.Context, path string) error {
	if err := checkSaveArgs(ctx, path); err != nil {
		return err
	}

	cache.mu.RLock()
	if cache.account == "" {
		cache.mu.RUnlock()
		return fmt.Errorf("保存成员缓存: %w: 账号尚未绑定", ErrInvalidKey)
	}
	document := membersFile{
		Format:  fileFormat,
		Account: cache.account,
		Rooms:   make([]roomFile, 0),
	}
	roomNames := make(map[string]struct{}, len(cache.rooms)+len(cache.loaded))
	for room := range cache.rooms {
		roomNames[room] = struct{}{}
	}
	for room := range cache.loaded {
		roomNames[room] = struct{}{}
	}
	rooms := make([]string, 0, len(roomNames))
	for room := range roomNames {
		rooms = append(rooms, room)
	}
	type memberSnapshot struct {
		room    string                 // 群 username
		loaded  bool                   // 完整名单是否已经加载
		members []*chatroomtype.Member // 该群的成员资料快照
	}
	snapshots := make([]memberSnapshot, 0, len(rooms))
	for _, roomName := range rooms {
		members := cache.rooms[roomName]
		snapshot := memberSnapshot{room: roomName, loaded: cache.loaded[roomName]}
		snapshot.members = make([]*chatroomtype.Member, 0, len(members))
		for _, member := range members {
			snapshot.members = append(snapshot.members, cloneMember(member))
		}
		snapshots = append(snapshots, snapshot)
	}
	cache.mu.RUnlock()
	sort.Slice(snapshots, func(left, right int) bool {
		return snapshots[left].room < snapshots[right].room
	})
	for _, snapshot := range snapshots {
		sort.Slice(snapshot.members, func(left, right int) bool {
			return snapshot.members[left].GetUsername() < snapshot.members[right].GetUsername()
		})
		room := roomFile{
			Username: snapshot.room,
			Loaded:   snapshot.loaded,
			Members:  make([]json.RawMessage, 0, len(snapshot.members)),
		}
		for _, member := range snapshot.members {
			raw, err := (protojson.MarshalOptions{UseProtoNames: true}).Marshal(member)
			if err != nil {
				return fmt.Errorf("编码成员缓存 %q: %w", path, err)
			}
			room.Members = append(room.Members, raw)
		}
		document.Rooms = append(document.Rooms, room)
	}

	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return fmt.Errorf("编码成员缓存 %q: %w", path, err)
	}
	return writeCacheFile(ctx, path, data)
}

// checkLoadArgs 验证缓存加载路径和调用上下文
func checkLoadArgs(ctx context.Context, path string) error {
	if ctx == nil {
		return fmt.Errorf("加载缓存: %w: context 为空", ErrInvalidKey)
	}
	if path == "" {
		return fmt.Errorf("加载缓存: %w: 文件路径为空", ErrInvalidKey)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("加载缓存: %w", err)
	}
	return nil
}

// checkSaveArgs 验证缓存保存路径和调用上下文
func checkSaveArgs(ctx context.Context, path string) error {
	if ctx == nil {
		return fmt.Errorf("保存缓存: %w: context 为空", ErrInvalidKey)
	}
	if path == "" {
		return fmt.Errorf("保存缓存: %w: 文件路径为空", ErrInvalidKey)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("保存缓存: %w", err)
	}
	return nil
}

// decodeStrictJSON 解码一个 JSON 文档并拒绝未知字段和尾随内容
func decodeStrictJSON(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("存在尾随 JSON 值")
		}
		return err
	}
	return nil
}

// fileFormatError 为缓存文件结构错误添加可识别分类和路径
func fileFormatError(path string, err error) error {
	return fmt.Errorf("读取缓存 %q: %w: %w", path, ErrFileFormat, err)
}

// writeCacheFile 将数据写入同目录临时文件后替换目标文件
func writeCacheFile(ctx context.Context, path string, data []byte) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("保存缓存 %q: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("创建缓存目录 %q: %w", filepath.Dir(path), err)
	}

	file, err := os.CreateTemp(filepath.Dir(path), ".cache-*.tmp")
	if err != nil {
		return fmt.Errorf("创建缓存临时文件 %q: %w", path, err)
	}
	temporary := file.Name()
	defer func() {
		_ = file.Close()
		_ = os.Remove(temporary)
	}()
	if err := file.Chmod(0o600); err != nil {
		return fmt.Errorf("设置缓存临时文件权限 %q: %w", temporary, err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("保存缓存 %q: %w", path, err)
	}
	written, writeErr := file.Write(data)
	if writeErr == nil && written != len(data) {
		writeErr = io.ErrShortWrite
	}
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return fmt.Errorf("写入缓存临时文件 %q: %w", temporary, err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("保存缓存 %q: %w", path, err)
	}
	if err := os.Rename(temporary, path); err != nil {
		return fmt.Errorf("替换缓存文件 %q: %w", path, err)
	}
	return nil
}

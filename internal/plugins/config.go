package plugins

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/pelletier/go-toml/v2"
)

// Config 保存插件公共选项和业务配置，可直接进行 TOML 编解码
type Config struct {
	Enabled   *bool          `toml:"enabled,omitempty"`                                             // 是否启用，nil 使用 true
	Priority  *int32         `toml:"priority,omitempty"`                                            // 路由优先级，nil 使用元数据值
	Next      *bool          `toml:"next,omitempty"`                                                // 消费成功后是否继续，nil 使用元数据值
	LimitMode *string        `toml:"mode,omitempty" validate:"omitempty,oneof=blacklist whitelist"` // 名单模式，nil 使用 blacklist
	Limits    []string       `toml:"limits,omitempty" validate:"dive,required"`                     // 限制名单 key
	Config    map[string]any `toml:"config" validate:"-"`                                           // 插件自有业务配置
}

// readConfig 解码并校验部署文件中的所有插件配置
func (manager *Manager) readConfig() (map[string]*Config, error) {
	configPath := filepath.Join(manager.directory, "config.toml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取插件配置 %q: %w", configPath, err)
	}

	configs := make(map[string]*Config)
	decoder := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields()
	if err := decoder.Decode(&configs); err != nil {
		return nil, fmt.Errorf("解码插件配置 %q: %w", configPath, configDecodeError(err))
	}
	if configs == nil {
		configs = make(map[string]*Config)
	}
	if manager.validate == nil {
		return nil, errors.New("插件配置校验器未初始化")
	}

	if err := manager.validate.Var(configs, "dive,required"); err != nil {
		validationErrors, ok := errors.AsType[validator.ValidationErrors](err)
		if !ok {
			return nil, errors.New("校验插件配置失败")
		}

		problems := make([]error, 0, len(validationErrors))
		for _, e := range validationErrors {
			problems = append(problems, fmt.Errorf("字段 %s 不满足 %s 校验", e.Namespace(), e.Tag()))
		}
		return nil, fmt.Errorf("校验插件配置 %q: %w", configPath, errors.Join(problems...))
	}

	return configs, nil
}

// writeConfig 将插件配置原子写入部署文件
func (manager *Manager) writeConfig(configs map[string]*Config) error {
	data, err := toml.Marshal(configs)
	if err != nil {
		return errors.New("序列化插件配置失败")
	}

	configPath := filepath.Join(manager.directory, "config.toml")
	file, err := os.CreateTemp(manager.directory, ".plugins-*.tmp")
	if err != nil {
		return fmt.Errorf("创建插件配置临时文件: %w", err)
	}
	temporaryPath := file.Name()
	defer func() {
		_ = file.Close()
		_ = os.Remove(temporaryPath)
	}()

	if err := file.Chmod(0o600); err != nil {
		return fmt.Errorf("设置插件配置文件权限: %w", err)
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
		return fmt.Errorf("写入插件配置临时文件: %w", err)
	}

	if err := os.Rename(temporaryPath, configPath); err != nil {
		return fmt.Errorf("替换插件配置文件 %q: %w", configPath, err)
	}
	return nil
}

// writeDefaultConfig 在磁盘缺少业务表时写入模板，不覆盖并行编辑的配置和公共选项
func (manager *Manager) writeDefaultConfig(id string, defaults map[string]any) error {
	manager.mu.Lock()
	defer manager.mu.Unlock()

	data, err := os.ReadFile(filepath.Join(manager.directory, "config.toml"))
	if err != nil {
		return fmt.Errorf("读取插件配置以补充默认值: %w", err)
	}
	document := make(map[string]map[string]any)
	if err := toml.Unmarshal(data, &document); err != nil {
		return fmt.Errorf("解码插件配置以补充默认值: %w", configDecodeError(err))
	}
	if section := document[id]; section != nil {
		if _, exists := section["config"]; exists {
			return nil
		}
	}

	configs, err := manager.readConfig()
	if err != nil {
		return err
	}
	if configs[id] == nil {
		configs[id] = &Config{}
	}
	configs[id].Config = defaults
	return manager.writeConfig(configs)
}

// saveEnabled 持锁更新磁盘与内存中的启用策略
func (manager *Manager) saveEnabled(id string, enabled bool) error {
	manager.mu.Lock()
	defer manager.mu.Unlock()

	diskConfigs, err := manager.readConfig()
	if err != nil {
		return err
	}
	config := diskConfigs[id]
	if config == nil {
		config = &Config{}
		diskConfigs[id] = config
	}
	config.Enabled = &enabled
	if err := manager.writeConfig(diskConfigs); err != nil {
		return err
	}

	accepted := manager.configs[id]
	if accepted == nil {
		accepted = &Config{}
	}
	updated := *accepted
	enabledValue := enabled
	updated.Enabled = &enabledValue
	if manager.configs == nil {
		manager.configs = make(map[string]*Config)
	}
	manager.configs[id] = &updated
	return nil
}

// configDecodeError 提取安全的 TOML 字段和位置诊断
func configDecodeError(err error) error {
	if missing, ok := errors.AsType[*toml.StrictMissingError](err); ok && len(missing.Errors) > 0 {
		field := missing.Errors[0]
		row, column := field.Position()
		return fmt.Errorf(
			"未知字段 %q（第 %d 行，第 %d 列）",
			strings.Join(field.Key(), "."),
			row,
			column,
		)
	}

	if decode, ok := errors.AsType[*toml.DecodeError](err); ok {
		row, column := decode.Position()
		return fmt.Errorf(
			"TOML 语法或字段类型错误，字段 %q（第 %d 行，第 %d 列）",
			strings.Join(decode.Key(), "."),
			row,
			column,
		)
	}

	return errors.New("TOML 解码失败")
}

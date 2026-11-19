package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// Load 读取配置，文件不存在时序列化默认配置创建，非法文件原样保留
func Load(path string) (*Config, error) {
	if path == "" {
		return nil, fmt.Errorf("读取 Frame 配置: 路径不能为空")
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if err := createDefault(path, Defaults()); err != nil {
			return nil, err
		}
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, fmt.Errorf("读取 Frame 配置 %q: %w", path, err)
	}

	cfg := Defaults()
	decoder := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("解码 Frame 配置 %q: %w", path, safeDecodeError(err))
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("校验 Frame 配置 %q: %w", path, err)
	}
	return &cfg, nil
}

// createDefault 序列化配置默认值并以独占方式创建首启文件
func createDefault(path string, cfg Config) error {
	data, err := toml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("序列化 Frame 默认配置: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("创建 Frame 配置目录 %q: %w", filepath.Dir(path), err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("创建 Frame 默认配置 %q: %w", path, err)
	}
	written, writeErr := file.Write(data)
	if writeErr == nil && written != len(data) {
		writeErr = io.ErrShortWrite
	}
	syncErr := file.Sync()
	closeErr := file.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		removeErr := os.Remove(path)
		return fmt.Errorf("保存 Frame 默认配置 %q: %w", path, errors.Join(err, removeErr))
	}
	return nil
}

// safeDecodeError 仅保留字段名和位置，避免底层错误输出 Token 原文
func safeDecodeError(err error) error {
	if missing, ok := errors.AsType[*toml.StrictMissingError](err); ok {
		fields := make([]error, 0, len(missing.Errors))
		for _, field := range missing.Errors {
			row, column := field.Position()
			fields = append(fields, fmt.Errorf(
				"%w: 未知字段 %q（第 %d 行，第 %d 列）",
				ErrInvalidConfig,
				strings.Join(field.Key(), "."),
				row,
				column,
			))
		}
		return errors.Join(fields...)
	}
	if decode, ok := errors.AsType[*toml.DecodeError](err); ok {
		row, column := decode.Position()
		return fmt.Errorf(
			"%w: TOML 语法或字段类型错误，字段 %q（第 %d 行，第 %d 列）",
			ErrInvalidConfig,
			strings.Join(decode.Key(), "."),
			row,
			column,
		)
	}
	return fmt.Errorf("%w: TOML 解码失败", ErrInvalidConfig)
}

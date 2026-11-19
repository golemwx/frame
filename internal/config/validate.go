package config

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// ErrInvalidConfig 用于识别 TOML 解码或运行参数校验失败
var ErrInvalidConfig = errors.New("Frame 配置无效")

// Validate 按结构体标签检查配置字段，不修改配置
func (cfg *Config) Validate() error {
	if cfg == nil {
		return fmt.Errorf("%w: 配置为空", ErrInvalidConfig)
	}
	return validateStruct(cfg)
}

// Validate 按结构体标签检查日志字段，供配置载入和日志独立构造共用
func (cfg LoggingConfig) Validate() error {
	return validateStruct(cfg)
}

// validateStruct 通过字段标签校验配置并返回不包含字段值的错误
func validateStruct(value any) error {
	engine := validator.New()
	engine.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("toml"), ",", 2)[0]
		if name == "" || name == "-" {
			return field.Name
		}
		return name
	})
	if err := engine.Struct(value); err != nil {
		if fields, ok := errors.AsType[validator.ValidationErrors](err); ok {
			problems := make([]error, 0, len(fields))
			for _, field := range fields {
				problems = append(problems, fmt.Errorf(
					"%w: %s 不满足 %s 约束",
					ErrInvalidConfig,
					field.Namespace(),
					field.Tag(),
				))
			}
			return errors.Join(problems...)
		}
		return fmt.Errorf("校验配置结构: %w", err)
	}
	return nil
}

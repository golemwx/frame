package logging

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/DeRuina/timberjack"
	"github.com/golemwx/frame/internal/config"
	"github.com/phsym/console-slog"
	"golang.org/x/term"
)

const (
	// logFileName 是 Frame 运行日志的文件名
	logFileName = "golem_frame.log"
	// backupTimeFormat 在轮转文件名中保留毫秒，避免同一秒轮转重名
	backupTimeFormat = "2006-01-02-15-04-05.000"
	// timeFormat 是日志记录使用的本地时间格式
	timeFormat = "2006-01-02 15:04:05"
)

// Logger 提供 slog 日志方法和显式关闭文件轮转资源的能力
type Logger struct {
	*slog.Logger // 业务组件使用的标准结构化日志 API

	file      *timberjack.Logger // 本包拥有的文件轮转器
	closeOnce sync.Once          // 保证轮转器只关闭一次
	closeErr  error              // 记录轮转器首次关闭的错误
}

// New 按配置创建文本日志器，consoleWriter 为借用的控制台输出目标
func New(cfg config.LoggingConfig, logDir string, consoleWriter io.Writer) (*Logger, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("校验日志配置失败: %w", err)
	}

	level, err := parseLevel(cfg.Level)
	if err != nil {
		return nil, err
	}

	if consoleWriter == nil {
		consoleWriter = os.Stderr
	}

	var fileWriter *timberjack.Logger
	handlers := make([]slog.Handler, 0, 2)
	if cfg.Output == "console" || cfg.Output == "both" {
		handlers = append(handlers, consoleHandler(consoleWriter, cfg, level))
	}
	if cfg.Output == "file" || cfg.Output == "both" {
		fileWriter, err = newFileWriter(logDir, cfg)
		if err != nil {
			return nil, err
		}
		handlers = append(handlers, console.NewHandler(fileWriter, &console.HandlerOptions{
			Level:      level,
			NoColor:    true,
			AddSource:  cfg.AddSource,
			TimeFormat: timeFormat,
		}))
	}

	var base slog.Handler
	switch len(handlers) {
	case 0:
		return nil, errors.New("日志输出方式未启用")
	case 1:
		base = handlers[0]
	default:
		base = slog.NewMultiHandler(handlers...)
	}

	return &Logger{
		Logger: slog.New(base),
		file:   fileWriter,
	}, nil
}

// Close 关闭 Frame 拥有的文件轮转器，调用方应先停止日志写入
func (l *Logger) Close() error {
	l.closeOnce.Do(func() {
		if l.file != nil {
			l.closeErr = l.file.Close()
		}
	})

	return l.closeErr
}

// consoleHandler 创建仅在控制台使用的彩色文本 handler
func consoleHandler(writer io.Writer, cfg config.LoggingConfig, level slog.Leveler) slog.Handler {
	noColor := true
	if file, ok := writer.(*os.File); ok {
		noColor = !cfg.ANSI || !term.IsTerminal(int(file.Fd()))
	}

	return console.NewHandler(writer, &console.HandlerOptions{
		Level:      level,
		NoColor:    noColor,
		AddSource:  cfg.AddSource,
		TimeFormat: timeFormat,
	})
}

// newFileWriter 校验日志目录可写后创建具备大小、日期、数量和压缩策略的轮转器
func newFileWriter(logDir string, cfg config.LoggingConfig) (*timberjack.Logger, error) {
	if logDir == "" {
		return nil, errors.New("文件日志目录不能为空")
	}

	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建日志目录 %q 失败: %w", logDir, err)
	}

	path := filepath.Join(logDir, logFileName)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("打开日志文件 %q 失败: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("关闭日志文件预检句柄 %q 失败: %w", path, err)
	}

	return &timberjack.Logger{
		Filename:         path,
		MaxSize:          cfg.MaxSize,
		MaxBackups:       cfg.MaxBackups,
		MaxAge:           cfg.MaxAge,
		Compression:      cfg.Compress,
		LocalTime:        true,
		RotateAt:         []string{"00:00"},
		BackupTimeFormat: backupTimeFormat,
		FileMode:         0o644,
	}, nil
}

// parseLevel 将配置级别转换成 slog 的标准等级
func parseLevel(value string) (slog.Level, error) {
	switch value {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("无效的日志级别 %q", value)
	}
}

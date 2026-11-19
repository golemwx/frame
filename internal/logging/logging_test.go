package logging

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golemwx/frame/internal/config"
)

// TestNewOutputsAndAttributes 验证输出模式、级别过滤及结构化字段
func TestNewOutputsAndAttributes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string // 输出模式的测试名称
		output     string // 配置的输出方式
		wantFile   bool   // 是否预期写入文件
		wantStream bool   // 是否预期写入控制台
	}{
		{name: "console", output: "console", wantStream: true},
		{name: "file", output: "file", wantFile: true},
		{name: "both", output: "both", wantFile: true, wantStream: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stream := &bytes.Buffer{}
			logDir := filepath.Join(t.TempDir(), "logs")
			cfg := testLoggingConfig()
			cfg.Output = test.output
			cfg.Level = "warn"

			logger, err := New(cfg, logDir, stream)
			if err != nil {
				t.Fatalf("创建日志器失败: %v", err)
			}
			defer func() {
				if err := logger.Close(); err != nil {
					t.Errorf("关闭日志器失败: %v", err)
				}
			}()

			logger.Debug("filtered debug")
			logger.Info("filtered info")
			logger.With("service", "frame").WithGroup("plugin").Warn("started", "id", "echo")

			if test.wantStream {
				got := stream.String()
				if strings.Contains(got, "filtered") || !strings.Contains(got, "service=frame") ||
					!strings.Contains(got, "plugin.id=echo") || !strings.Contains(got, "started") {
					t.Errorf("控制台日志没有正确过滤或保留属性分组: %q", got)
				}
				if strings.ContainsRune(got, '\x1b') {
					t.Errorf("非终端 writer 不应包含 ANSI 控制码")
				}
			} else if stream.Len() != 0 {
				t.Errorf("文件模式产生了控制台输出: %q", stream.String())
			}

			path := filepath.Join(logDir, logFileName)
			data, err := os.ReadFile(path)
			if test.wantFile {
				if err != nil {
					t.Fatalf("读取日志文件失败: %v", err)
				}
				if strings.Contains(string(data), "filtered") || !strings.Contains(string(data), "service=frame") ||
					!strings.Contains(string(data), "plugin.id=echo") {
					t.Errorf("文件日志没有正确过滤或保留属性分组: %q", data)
				}
			} else if !os.IsNotExist(err) {
				t.Errorf("控制台模式不应创建日志文件，读取错误: %v", err)
			}
		})
	}
}

// TestNewRejectsInvalidConfigAndFilePath 验证配置错误和不可写路径会在构造阶段返回
func TestNewRejectsInvalidConfigAndFilePath(t *testing.T) {
	t.Parallel()

	stream := &bytes.Buffer{}
	cfg := testLoggingConfig()
	cfg.Output = "json"
	if _, err := New(cfg, t.TempDir(), stream); err == nil {
		t.Fatal("不支持的输出方式应返回错误")
	}

	cfg.Output = "file"
	filePath := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(filePath, []byte("x"), 0o600); err != nil {
		t.Fatalf("创建路径冲突文件失败: %v", err)
	}
	if _, err := New(cfg, filepath.Join(filePath, "logs"), stream); err == nil {
		t.Fatal("不可创建的日志目录应在构造阶段返回错误")
	}
}

// TestLoggerConcurrentClose 验证并发重复关闭只清理一次文件轮转器
func TestLoggerConcurrentClose(t *testing.T) {
	t.Parallel()

	stream := &closeTrackingWriter{}
	logDir := t.TempDir()
	cfg := testLoggingConfig()
	logger, err := New(cfg, logDir, stream)
	if err != nil {
		t.Fatalf("创建日志器失败: %v", err)
	}

	logger.Info("before close")

	start := make(chan struct{})
	closeResults := make(chan error, 8)
	for range cap(closeResults) {
		go func() {
			<-start
			closeResults <- logger.Close()
		}()
	}
	close(start)

	for range cap(closeResults) {
		closeErr := <-closeResults
		if closeErr != nil {
			t.Errorf("关闭日志器失败: %v", closeErr)
		}
	}
	if stream.wasClosed {
		t.Error("日志器关闭了借用的控制台 writer")
	}
}

// TestFileRotationCompressesAndRetainsBackups 验证尺寸轮转、压缩及历史文件数量
func TestFileRotationCompressesAndRetainsBackups(t *testing.T) {
	t.Parallel()

	logDir := t.TempDir()
	cfg := testLoggingConfig()
	cfg.Output = "file"
	cfg.MaxSize = 1
	cfg.MaxBackups = 1
	cfg.Compress = "gzip"

	logger, err := New(cfg, logDir, nil)
	if err != nil {
		t.Fatalf("创建日志器失败: %v", err)
	}

	payload := strings.Repeat("x", 600*1024)
	for index := range 3 {
		logger.Info("rotation", "sequence", index, "payload", payload)
		time.Sleep(5 * time.Millisecond)
	}
	if err := logger.Close(); err != nil {
		t.Fatalf("轮转器关闭或清理历史文件失败: %v", err)
	}

	entries, err := os.ReadDir(logDir)
	if err != nil {
		t.Fatalf("读取日志目录失败: %v", err)
	}

	var backups []string
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".gz") {
			backups = append(backups, entry.Name())
		}
	}
	if len(backups) != 1 {
		t.Fatalf("gzip 历史文件数量 = %d，期望保留 1 个；目录内容: %v", len(backups), entries)
	}

	backup, err := os.Open(filepath.Join(logDir, backups[0]))
	if err != nil {
		t.Fatalf("打开 gzip 历史文件失败: %v", err)
	}
	gz, err := gzip.NewReader(backup)
	if err != nil {
		_ = backup.Close()
		t.Fatalf("读取 gzip 历史文件失败: %v", err)
	}
	compressedLog, readErr := io.ReadAll(gz)
	closeErr := gz.Close()
	fileCloseErr := backup.Close()
	if readErr != nil || closeErr != nil || fileCloseErr != nil {
		t.Fatalf("关闭或读取 gzip 历史文件失败: read=%v gzip-close=%v file-close=%v", readErr, closeErr, fileCloseErr)
	}
	if !strings.Contains(string(compressedLog), "sequence=0") && !strings.Contains(string(compressedLog), "sequence=1") {
		t.Errorf("轮转历史文件不含早期记录: %q", compressedLog[:min(len(compressedLog), 128)])
	}

	current, err := os.ReadFile(filepath.Join(logDir, logFileName))
	if err != nil {
		t.Fatalf("读取当前日志文件失败: %v", err)
	}
	if !strings.Contains(string(current), "sequence=2") {
		t.Errorf("当前日志文件缺少最后一条记录")
	}
}

// testLoggingConfig 返回测试使用的有效日志配置
func testLoggingConfig() config.LoggingConfig {
	return config.LoggingConfig{
		Level:      "debug",
		Output:     "both",
		MaxSize:    100,
		MaxAge:     7,
		MaxBackups: 10,
		Compress:   "gzip",
	}
}

// closeTrackingWriter 保留写入结果并记录资源是否被日志器关闭
type closeTrackingWriter struct {
	bytes.Buffer      // 供测试检查 writer 是否收到日志
	wasClosed    bool // 控制台 writer 是否被意外关闭
}

// Close 记录关闭状态以验证日志器不接管借用 writer
func (w *closeTrackingWriter) Close() error {
	w.wasClosed = true
	return nil
}

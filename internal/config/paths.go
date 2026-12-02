package config

import (
	"fmt"
	"path/filepath"
)

// Paths 保存由 Frame 工作目录解析出的绝对路径
type Paths struct {
	Workdir         string // Frame 启动工作目录
	FrameConfig     string // data/frame.toml
	Contacts        string // data/contacts.json
	Members         string // data/members.json
	Logs            string // data/logs
	PluginDirectory string // plugins 目录
	PluginConfig    string // plugins/config.toml
}

// ResolvePaths 基于指定工作目录解析 Frame 自有路径，不创建目录或读取文件
func ResolvePaths(workdir string) (Paths, error) {
	if workdir == "" {
		return Paths{}, fmt.Errorf("解析 Frame 运行路径: 工作目录不能为空")
	}
	absolute, err := filepath.Abs(workdir)
	if err != nil {
		return Paths{}, fmt.Errorf("解析 Frame 工作目录 %q: %w", workdir, err)
	}
	return Paths{
		Workdir:         absolute,
		FrameConfig:     filepath.Join(absolute, "data", "frame.toml"),
		Contacts:        filepath.Join(absolute, "data", "contacts.json"),
		Members:         filepath.Join(absolute, "data", "members.json"),
		Logs:            filepath.Join(absolute, "data", "logs"),
		PluginDirectory: filepath.Join(absolute, "plugins"),
		PluginConfig:    filepath.Join(absolute, "plugins", "config.toml"),
	}, nil
}

package main

import (
	"fmt"
	"os"
)

// main 提示当前是骨架入口，完成私有 Core 接入后在此调用共享 app
func main() {
	fmt.Fprintln(os.Stderr, "frame-lib 尚未实现运行流程，请按 docs/开发任务与验收.md 完成应用与 Lib 接入")
	os.Exit(2)
}

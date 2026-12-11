// openTools 主程序入口
// 启动器核心：托盘常驻、全局快捷键呼出面板、搜索应用并启动
package main

import (
	"github.com/xuejike/opentools/internal/logx"

	"github.com/egoist/mygo"
	"github.com/xuejike/opentools/internal/shell"
	"github.com/xuejike/opentools/internal/store"
)

func main() {
	// 单实例锁定：如果已有实例在运行，激活它并退出
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	// 初始化存储
	db, err := store.Open()
	if err != nil {
		logx.Fatalf("打开数据库失败: %v", err)
	}
	defer db.Close()

	// 创建启动器
	launcher := shell.NewLauncher(db)

	// 配置应用
	mygo.App.SetName("openTools")
	// 不显示 Dock 图标 / 任务栏按钮（macOS / Windows 面板窗口自动处理）
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	// 无窗口时保持运行
	mygo.App.OnWindowAllClosed(func() {})
	// 第二个实例尝试启动时，显示面板
	mygo.App.OnSecondInstance(func([]string, string) { launcher.Show() })

	// 就绪后初始化
	mygo.App.WhenReady(launcher.Ready)

	// 运行事件循环
	if err := mygo.App.Run(); err != nil {
		logx.Fatal(err)
	}
}

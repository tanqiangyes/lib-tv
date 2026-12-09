// Package main 是 P0 spike（任务票 #026 / GitHub #26）。
//
// 验证目标（SPEC §11.1）：
//  1. purego 模式（-tags nocgo / CGO_ENABLED=0）动态加载 libmpv-2.dll；
//  2. mygo Window.NativeHandle() 获取 Windows HWND；
//  3. mpv wid 嵌入 MyGo 窗口渲染视频画面。
//
// 结论将回填 SPEC §2.2。本程序为临时验证页，不进正式 UI 流程。
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/gen2brain/go-mpv"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// samplePath 测试样例（仓库内相对路径，须从仓库根运行）。
const samplePath = `internal/infrastructure/engine/mpv/testdata/sample.mp4`

func view(c *ui.Context) {
	theme.Apply(c)
	tk := theme.TokensOf(c)
	ui.Column(c).Fill().Center().Background(tk.BgContainer).Children(func() {
		ui.Text(c, "LibTV mpv spike (#26)：视频画面以 wid 子窗口叠加于 MyGo 窗口之上")
		ui.Text(c, "关闭本窗口即结束验证").FontSize(12).TextColor(tk.TextSecondary)
	})
}

func main() {
	var win *mygo.Window

	mygo.App.WhenReady(func() {
		win = mygo.NewWindow(mygo.WindowOptions{
			Title:   "LibTV mpv spike (#26)",
			Width:   960,
			Height:  600,
			Content: ui.View(view),
		})

		// ② 原生句柄
		hwnd := win.NativeHandle()
		fmt.Printf("[spike] HWND = 0x%x\n", hwnd)

		// ① purego 加载（包 init 已 dlopen libmpv-2.dll；此处确认实例可用）
		m := mpv.New()

		// ③ wid 嵌入：option 必须在 Initialize 之前设置
		if err := m.SetPropertyString("wid", fmt.Sprintf("%d", hwnd)); err != nil {
			log.Fatalf("[spike] set wid: %v", err)
		}
		_ = m.SetPropertyString("force-window", "yes")
		_ = m.SetPropertyString("loop-file", "inf")
		if err := m.Initialize(); err != nil {
			log.Fatalf("[spike] initialize: %v", err)
		}
		fmt.Println("[spike] mpv initialized (purego mode)")

		if err := m.Command([]string{"loadfile", samplePath}); err != nil {
			log.Fatalf("[spike] loadfile: %v", err)
		}
		fmt.Println("[spike] loadfile ok")

		// 事件泵（单 goroutine 消费，打印事件作为证据）
		go func() {
			for {
				ev := m.WaitEvent(0.5)
				if ev == nil {
					continue
				}
				fmt.Printf("[spike][event] %+v\n", ev)
				_ = time.Now()
			}
		}()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

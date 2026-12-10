// Package main 诊断：验证 purego mpv 能否加载中文路径的 flac 文件。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gen2brain/go-mpv"
)

func main() {
	// 找 E:\音乐 下第一个 flac
	var flac string
	filepath.WalkDir(`E:\音乐`, func(path string, d os.DirEntry, err error) error {
		if flac != "" || err != nil || d.IsDir() {
			return nil
		}
		if strings.HasSuffix(strings.ToLower(path), ".flac") {
			flac = path
		}
		return nil
	})
	if flac == "" {
		fmt.Println("未找到 flac 文件")
		return
	}
	fmt.Println("[diag] 测试文件:", flac)

	m := mpv.New()
	_ = m.SetPropertyString("audio-display", "no")
	_ = m.SetPropertyString("vo", "null") // 不渲染视频，仅测试加载
	if err := m.Initialize(); err != nil {
		fmt.Println("[diag] initialize 失败:", err)
		return
	}
	fmt.Println("[diag] initialized")

	if err := m.Command([]string{"loadfile", flac, "replace"}); err != nil {
		fmt.Println("[diag] loadfile 失败:", err)
		return
	}
	fmt.Println("[diag] loadfile 已发出，等待事件…")

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		ev := m.WaitEvent(0.2)
		if ev == nil {
			continue
		}
		fmt.Println("[diag][event]", ev.EventID.String())
		if ev.EventID == 8 { // file-loaded
			// 查询 time-pos
			time.Sleep(2 * time.Second)
			v, err := m.GetProperty("time-pos", 5) // FORMAT_DOUBLE
			fmt.Println("[diag] time-pos =", v, "err =", err)
			fmt.Println("[diag] ✅ 中文路径播放成功！")
			m.Command([]string{"stop"})
			return
		}
		if ev.EventID == 7 { // end-file
			ef := ev.EndFile()
			fmt.Println("[diag] ❌ end-file reason =", ef.Reason.String(), "error =", ef.Error)
			return
		}
	}
	fmt.Println("[diag] ⚠️ 10 秒内无 file-loaded/end-file 事件")
}

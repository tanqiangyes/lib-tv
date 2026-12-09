// Package main 是 LibTV 的组合根（composition root）。
//
// 职责：
//  1. 构造各层依赖（domain 接口 ← infrastructure 实现）并注入应用服务；
//  2. 注册内置插件；
//  3. 启动 MyGo 应用与主窗口。
//
// 本文件是唯一允许知道所有具体类型的地方（SPEC §2.2）。
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// mainView 是骨架阶段的最小视图：仅验证主题接入与窗口启动。
// 主框架导航（SideNav/Header/路由）在 #002 中实现。
func mainView(c *ui.Context) {
	theme.Apply(c)

	ui.Column(c).
		Fill().
		Center().
		Background(theme.TokensOf(c).BgContainer).
		Children(func() {
			ui.Text(c, "LibTV")
		})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "LibTV",
			Width:   1120,
			Height:  720,
			Content: ui.View(mainView),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

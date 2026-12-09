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
	"github.com/tanqiangyes/lib-tv/internal/interfaces/app"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(app.WindowOptions())
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

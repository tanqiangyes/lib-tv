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
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	mpvengine "github.com/tanqiangyes/lib-tv/internal/infrastructure/engine/mpv"
	"github.com/tanqiangyes/lib-tv/internal/infrastructure/metadata"
	"github.com/tanqiangyes/lib-tv/internal/infrastructure/plugins/sample"
	"github.com/tanqiangyes/lib-tv/internal/infrastructure/scanner"
	"github.com/tanqiangyes/lib-tv/internal/infrastructure/storage/sqlite"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/app"
)

func main() {
	// 存储底座：用户数据目录/LibTV/libtv.db（WAL，SPEC §3.3）
	base, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("resolve user config dir: %v", err)
	}
	db, err := sqlite.Open(filepath.Join(base, "LibTV", "libtv.db"))
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := sqlite.Migrate(db); err != nil {
		log.Fatalf("migrate database: %v", err)
	}

	settingsSvc, err := service.NewSettingsService(context.Background(), sqlite.NewSettingsRepository(db))
	if err != nil {
		log.Fatalf("init settings service: %v", err)
	}

	// 播放引擎（libmpv 适配器，purego 动态加载；运行需 libmpv-2.dll 可被发现）
	eng := mpvengine.NewEngine()
	playbackSvc := service.NewPlaybackService(eng)

	// 媒体库服务
	libRepo := sqlite.NewLibraryRepository(db)
	scanner := &scanner.Scanner{}
	metaSvc := metadata.NewService(filepath.Join(base, "LibTV", "covers"))
	libSvc := service.NewLibraryService(libRepo, scanner, metaSvc)

	// 设置媒体库服务到播放服务（用于历史记录）
	playbackSvc.SetLibraryService(libSvc)

	// 应用默认倍速（FR-10 持久化）
	if speed := settingsSvc.Snapshot().DefaultSpeed; speed != 1.0 {
		_ = playbackSvc.SetSpeed(context.Background(), speed)
	}

	// 注入 interfaces 层
	app.Init(app.Deps{Settings: settingsSvc, Playback: playbackSvc, Library: libSvc})

	// 注册内置插件（FR-24）
	if err := app.RegisterPlugin(sample.New()); err != nil {
		log.Fatalf("register sample plugin: %v", err)
	}

	mygo.App.WhenReady(func() {
		// 语言设置非 follow 时，启动即应用（FR-25）
		if lang := settingsSvc.Snapshot().Language; lang != "follow" {
			mygo.App.SetLocale(lang)
		}
		win := mygo.NewWindow(app.WindowOptions())
		app.SetWindow(win)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

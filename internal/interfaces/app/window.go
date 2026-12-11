package app

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/viewmodel"
)

var (
	frameCount int
	uiCtx      *ui.Context // 保存渲染上下文，后台 ticker 触发重渲染
)

// startRenderLoop 启动后台渲染循环：定期 Invalidate 触发帧，
// 使 FrameTick（事件消费/进度同步/表面布局）得以执行。
// MyGo 原生 UI 视图默认只在交互时重渲染；播放状态需要主动请求帧。
func startRenderLoop(ctx *ui.Context) {
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond) // ~10fps 足够进度条/状态更新
		defer ticker.Stop()
		for range ticker.C {
			ctx.Invalidate() // "requests a frame from any goroutine"
		}
	}()
}

// Root 是应用根视图：自定义标题栏 + 侧栏 + 内容卡片 + Toast 宿主。
func Root(c *ui.Context) {
	applyTheme(c)
	tk := theme.TokensOf(c)

	// 首帧保存渲染上下文并启动渲染循环
	if uiCtx == nil {
		uiCtx = c
		startRenderLoop(c)
	}

	// 当前路由（供页面 FrameTick 判断激活状态）
	current := state.current()

	// 页面每帧钩子：事件消费、进度同步、表面布局
	if audioPage != nil {
		audioPage.FrameTick(current == routePlayerAudio)
	}
	if videoPage != nil {
		videoPage.FrameTick(current == routePlayerVideo)
	}

	page := ui.Column(c).Fill()
	if !c.Vibrancy() {
		page.Background(tk.BgLayout)
	}
	page.Children(func() {
		titleBar(c)
		ui.Row(c).Grow(1).Basis(0).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			sidebar(c)
			contentCard(c)
		})
		feedback.ToastHost(c, feedback.ToastHostProps{})

		// Toast 总线：每帧 Drain 待显示消息 → ToastHost（FR-27）
		if bus := viewmodel.Bus(); bus != nil {
			for _, msg := range bus.Drain() {
				feedback.ShowToast(c, feedback.ToastProps{
					Title: msg.Text,
					Type:  msg.ToFeedbackType(),
				})
			}
		}
	})
}

// applyTheme 按设置应用主题：follow 跟随系统外观，light/dark 手动指定（FR-26）。
func applyTheme(c *ui.Context) {
	cfg := theme.Default()
	switch state.themeMode {
	case "light":
		c.SetTheme(cfg.Theme(false))
	case "dark":
		c.SetTheme(cfg.Theme(true))
	default:
		cfg.Apply(c)
	}
}

// WindowOptions 返回主窗口配置（组合根调用）。
func WindowOptions() mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:           locales.AppName(),
		Width:           1120,
		Height:          720,
		MinWidth:        960,
		MinHeight:       600,
		TitleBarStyle:   mygo.TitleBarHidden,
		Vibrancy:        mygo.VibrancySidebar,
		BackgroundColor: "light-dark(#f8f8f8, #000000)",
		Content:         ui.View(Root),
	}
}

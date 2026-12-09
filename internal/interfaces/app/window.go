package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// Root 是应用根视图：自定义标题栏 + 侧栏 + 内容卡片 + Toast 宿主。
func Root(c *ui.Context) {
	applyTheme(c)
	tk := theme.TokensOf(c)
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

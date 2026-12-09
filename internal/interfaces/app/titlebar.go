package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// 自定义标题栏常量（系统标题栏隐藏，Windows 下右侧由系统绘制窗口控制按钮）。
const (
	titleBarHeight  = 40
	titleBarPadding = 12
	trafficLightEnd = 80
	navGroupMinimum = 116
)

// titleBar 渲染拖拽区 + 侧栏折叠按钮 + 应用名。
func titleBar(c *ui.Context) {
	bar := c.TitleBar()
	height := float32(titleBarHeight)
	if bar.Height > 0 {
		height = bar.Height
	}
	inset := float32(0)
	if bar.Left > 0 {
		inset = max(bar.Left+8, trafficLightEnd) - titleBarPadding
	}
	ui.Row(c).Height(height).Shrink(0).AlignItems(ui.Center).
		Padding(0, bar.Right+titleBarPadding, 0, titleBarPadding).DragWindow().Children(func() {
		nav := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(8).Padding(0, 8, 0, inset)
		if state.sidebarOpen {
			nav.Width(max(state.sidebarWidth-titleBarPadding, navGroupMinimum+inset))
		} else {
			nav.Width(navGroupMinimum + inset)
		}
		nav.Children(func() {
			icon := lucide.PanelLeftClose()
			if !state.sidebarOpen {
				icon = lucide.PanelLeftOpen()
			}
			if action.ActionIcon(c, icon, action.ActionIconProps{
				Size: theme.Small, Title: locales.In(c.Locale()).TitleBarToggleSidebar,
			}).Clicked() {
				state.sidebarOpen = !state.sidebarOpen
			}
			ui.Text(c, tr(c).AppName).FontWeight(600).SingleLine()
		})
	})
}

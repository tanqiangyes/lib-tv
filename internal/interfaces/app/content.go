package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// contentCard 渲染右侧内容卡片：页头（图标 + 路由标题）+ 路由视图滚动区。
func contentCard(c *ui.Context) {
	tk := theme.TokensOf(c)
	key := state.current()
	r := routeOf(key)
	inset := float32(0)
	if !state.sidebarOpen {
		inset = 8
	}
	edge := tk.Border
	if tk.Dark {
		edge = tk.BorderSecondary
	}
	ui.Column(c).Grow(1).Basis(0).MinWidth(0).Margin(0, 8, 8, inset).
		Radius(tk.BorderRadiusLG).Background(tk.BgContainer).Border(1, edge).Clip().
		Children(func() {
			ui.Row(c).Height(46).Shrink(0).Padding(8).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, r.icon()).FontSize(16).TextColor(tk.TextSecondary)
				ui.Text(c, r.title(tr(c))).FontWeight(500)
			})
			ui.Scroll(c.Key("page-" + key)).Grow(1).Basis(0).Children(func() { r.view(c) })
		})
}

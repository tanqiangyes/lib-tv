package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// navItem 渲染单个导航项，返回是否被点击（模式取自 lobe-mygo desktop 示例）。
type navItemProps struct {
	label  string
	icon   func() *ui.SVG
	active bool
}

func navItem(c *ui.Context, tk *theme.Tokens, p navItemProps) bool {
	row := ui.ButtonBase(c).Label(p.label).Row().Height(36).PaddingX(4).Gap(8).AlignItems(ui.Center).
		Justify(ui.Start).Radius(tk.BorderRadius).Cursor(ui.CursorPointer)
	hovered := row.Hovered()
	text, glyph := tk.TextSecondary, tk.TextDescription
	switch {
	case p.active && hovered:
		row.Background(tk.FillSecondary)
		text, glyph = tk.Primary, tk.PrimaryHover
	case p.active:
		row.Background(tk.FillTertiary)
		text, glyph = tk.Primary, tk.Primary
	case hovered:
		row.Background(tk.FillTertiary)
	}
	row.Children(func() {
		// accent 指示条：所有项等宽占位，仅选中项着色，保证对齐稳定
		indicator := ui.Row(c).Width(3).Height(18).Shrink(0).Radius(2)
		if p.active {
			indicator.Background(tk.Primary)
		}
		indicator.Children(func() {})
		ui.Row(c).Size(28, 28).Shrink(0).Center().TextColor(glyph).Children(func() {
			if p.icon != nil {
				ui.Icon(c, p.icon()).FontSize(18)
			}
		})
		ui.Text(c, p.label).TextColor(text).FontWeight(activeWeight(p.active)).SingleLine()
	})
	return row.Clicked()
}

func activeWeight(active bool) int {
	if active {
		return 500
	}
	return 400
}

// sidebar 渲染可折叠侧栏（DraggablePanel：可拖拽宽度、可折叠）。
func sidebar(c *ui.Context) {
	layout.DraggablePanel(c, &state.sidebarWidth, &state.sidebarOpen, layout.DraggablePanelProps{
		Placement: layout.Left,
		MinSize:   220,
		MaxSize:   360,
		NoToggle:  true,
		NoBorder:  true,
	}, func() {
		tk := theme.TokensOf(c)
		ui.Column(c).Fill().TextColor(tk.TextSecondary).Children(func() {
			ui.Scroll(c).Grow(1).Basis(0).Children(func() {
				ui.Column(c).PaddingX(4).PaddingY(8).Gap(1).Children(func() {
					m := tr(c)
					for _, key := range navRoutes {
						r := routeOf(key)
						if navItem(c.Key(key), tk, navItemProps{label: r.title(m), icon: r.icon, active: state.current() == key}) {
							state.navigate(key)
						}
					}
				})
			})
		})
	})
}

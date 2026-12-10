package plugins

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/plugin"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// Page 插件管理页面。
type Page struct {
	pluginMgr *service.PluginManager
}

// NewPage 创建插件管理页面。
func NewPage(pluginMgr *service.PluginManager) *Page {
	return &Page{pluginMgr: pluginMgr}
}

// View 渲染页面。
func (p *Page) View(c *ui.Context) {
	tk := theme.TokensOf(c)
	m := locales.In(c.Locale())

	// 加载插件列表
	list := p.pluginMgr.List()

	ui.Column(c).Fill().Gap(16).Padding(16).Children(func() {
		// 标题
		ui.Text(c, "插件").FontSize(20).FontWeight(600)

		// 内容区
		if len(list) == 0 {
			p.renderEmpty(c, m, tk)
		} else {
			p.renderList(c, list, m, tk)
		}
	})
}

// renderList 渲染插件列表。
func (p *Page) renderList(c *ui.Context, list []plugin.Descriptor, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Gap(8).Children(func() {
		for _, desc := range list {
			p.renderCard(c, desc, m, tk)
		}
	})
}

// renderCard 渲染插件卡片。
func (p *Page) renderCard(c *ui.Context, desc plugin.Descriptor, m locales.Messages, tk *theme.Tokens) {
	row := ui.Row(c).Padding(12).Radius(8).Background(tk.BgContainer).Gap(12).Children(func() {
		// 图标
		ui.Box(c).Size(40, 40).Radius(4).Background(tk.FillTertiary)

		// 信息
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Text(c, desc.Name).FontSize(14).FontWeight(500).MaxLines(1)
			ui.Text(c, desc.Author+" v"+desc.Version).FontSize(12).TextColor(tk.TextSecondary).MaxLines(1)
		})

		// 启停 Switch
		enabled := p.pluginMgr.IsEnabled(desc.ID)
		choice.Switch(c, &enabled, choice.SwitchProps{})
		if enabled != p.pluginMgr.IsEnabled(desc.ID) {
			_ = p.pluginMgr.SetEnabled(desc.ID, enabled)
		}
	})
	_ = row
}

// renderEmpty 渲染空态。
func (p *Page) renderEmpty(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Fill().Center().Gap(16).Children(func() {
		display.Empty(c, display.EmptyProps{
			Icon:        lucide.Puzzle(),
			Title:       m.PluginsEmpty(),
			Description: "",
		})
	})
}

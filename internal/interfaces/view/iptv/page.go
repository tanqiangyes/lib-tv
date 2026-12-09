package iptv

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// Page IPTV 页面。
type Page struct {
	netSvc      *service.NetworkService
	streamPanel *StreamPanel
}

// NewPage 创建 IPTV 页面。
func NewPage(netSvc *service.NetworkService) *Page {
	return &Page{
		netSvc:      netSvc,
		streamPanel: NewStreamPanel(netSvc),
	}
}

// View 渲染页面。
func (p *Page) View(c *ui.Context) {
	tk := theme.TokensOf(c)
	m := locales.In(c.Locale())

	ui.Column(c).Fill().Gap(16).Padding(16).Children(func() {
		// 标题和打开网络流按钮
		ui.Row(c).Gap(16).Children(func() {
			ui.Text(c, m.NavIPTV()).FontSize(20).FontWeight(600)
			p.streamPanel.View(c)
		})

		// 内容区（简化：显示空态）
		p.renderEmpty(c, m, tk)
	})
}

// renderEmpty 渲染空态。
func (p *Page) renderEmpty(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Fill().Center().Gap(16).Children(func() {
		display.Empty(c, display.EmptyProps{
			Icon:        lucide.Tv(),
			Title:       m.EmptyIPTVTitle(),
			Description: m.EmptyIPTVHint(),
		})
	})
}

package iptv

import (
	"context"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// StreamPanel 网络流入口面板（FR-3）。
type StreamPanel struct {
	netSvc   *service.NetworkService
	open     bool
	url      string
	invalid  bool
	retrying bool
}

// NewStreamPanel 创建网络流面板。
func NewStreamPanel(netSvc *service.NetworkService) *StreamPanel {
	return &StreamPanel{netSvc: netSvc}
}

// View 渲染网络流面板。
func (p *StreamPanel) View(c *ui.Context) {
	loc := locales.In(c.Locale())

	// 打开按钮
	if action.Button(c, loc.StreamOpen(), action.ButtonProps{Size: theme.Small}).Clicked() {
		p.open = true
	}

	// 弹出面板
	if p.open {
		p.renderPanel(c, loc)
	}
}

// renderPanel 渲染 URL 输入面板。
func (p *StreamPanel) renderPanel(c *ui.Context, loc locales.Messages) {
	ui.Column(c).Gap(12).Padding(12).Children(func() {
		// URL 输入
		field.Input(c, &p.url, field.InputProps{
			Placeholder: loc.StreamUrl(),
			Invalid:     p.invalid,
		})

		// 错误提示
		if p.invalid {
			ui.Text(c, loc.StreamInvalid()).FontSize(12).TextColor(theme.TokensOf(c).Error)
		}

		// 按钮组
		ui.Row(c).Gap(8).Children(func() {
			// 播放按钮
			if action.Button(c, loc.StreamPlaying(), action.ButtonProps{Variant: action.Primary}).Clicked() {
				p.openStream()
			}

			// 重试按钮（失败后显示）
			if p.retrying {
				if action.Button(c, loc.StreamRetry(), action.ButtonProps{Variant: action.Filled}).Clicked() {
					p.retry()
				}
			}

			// 取消按钮
			if action.Button(c, "取消", action.ButtonProps{}).Clicked() {
				p.open = false
				p.invalid = false
			}
		})
	})
}

// openStream 打开网络流。
func (p *StreamPanel) openStream() {
	// URL 校验
	if p.url == "" {
		p.invalid = true
		return
	}

	// 清除错误状态
	p.invalid = false

	// 打开流
	if err := p.netSvc.OpenStream(context.Background(), p.url); err != nil {
		p.invalid = true
		return
	}

	p.open = false
}

// retry 重试播放。
func (p *StreamPanel) retry() {
	if err := p.netSvc.OpenStream(context.Background(), p.url); err != nil {
		p.retrying = true
		return
	}
	p.retrying = false
}

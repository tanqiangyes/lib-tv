package playervideo

import (
	"context"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/settings"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// SubtitleStylePanel 字幕样式设置面板。
type SubtitleStylePanel struct {
	svc      *service.PlaybackService
	settings *service.SettingsService
	open     bool
	style    settings.SubtitleStyle
}

// NewSubtitleStylePanel 创建字幕样式面板。
func NewSubtitleStylePanel(svc *service.PlaybackService, settingsSvc *service.SettingsService) *SubtitleStylePanel {
	return &SubtitleStylePanel{
		svc:      svc,
		settings: settingsSvc,
		style:    settings.DefaultSubtitleStyle(),
	}
}

// View 渲染样式面板。
func (p *SubtitleStylePanel) View(c *ui.Context) {
	loc := locales.In(c.Locale())

	// 样式按钮
	if action.Button(c, loc.SubtitleStyle(), action.ButtonProps{Size: theme.Small}).Clicked() {
		p.open = true
	}

	// 弹出面板
	if p.open {
		p.renderPanel(c, loc)
	}
}

// renderPanel 渲染样式设置面板。
func (p *SubtitleStylePanel) renderPanel(c *ui.Context, loc locales.Messages) {
	// 简化实现：直接渲染面板内容（不使用 Popover，避免复杂参数）
	ui.Column(c).Gap(12).Padding(12).Children(func() {
		// 字号
		ui.Text(c, loc.SubtitleSize()+": "+strconv.Itoa(p.style.Size))
		ui.Row(c).Gap(8).Children(func() {
			if action.Button(c, "-", action.ButtonProps{Size: theme.Small}).Clicked() {
				if p.style.Size > 1 {
					p.style.Size--
					p.apply()
				}
			}
			if action.Button(c, "+", action.ButtonProps{Size: theme.Small}).Clicked() {
				if p.style.Size < 100 {
					p.style.Size++
					p.apply()
				}
			}
		})

		// 颜色（简化：预设颜色选择）
		ui.Text(c, loc.SubtitleColor()+": "+p.style.Color)
		ui.Row(c).Gap(8).Children(func() {
			colors := []string{"#FFFFFF", "#000000", "#FF0000", "#00FF00", "#0000FF"}
			for _, color := range colors {
				btn := ui.Box(c).Size(20, 20).Radius(4).Background(ui.Hex(color))
				if btn.Clicked() {
					p.style.Color = color
					p.apply()
				}
			}
		})

		// 描边
		ui.Text(c, loc.SubtitleBorder()+": "+strconv.Itoa(p.style.Border))
		ui.Row(c).Gap(8).Children(func() {
			if action.Button(c, "-", action.ButtonProps{Size: theme.Small}).Clicked() {
				if p.style.Border > 0 {
					p.style.Border--
					p.apply()
				}
			}
			if action.Button(c, "+", action.ButtonProps{Size: theme.Small}).Clicked() {
				if p.style.Border < 10 {
					p.style.Border++
					p.apply()
				}
			}
		})

		// 位置偏移
		ui.Text(c, loc.SubtitleOffset()+": "+strconv.Itoa(p.style.Offset))
		ui.Row(c).Gap(8).Children(func() {
			if action.Button(c, "-", action.ButtonProps{Size: theme.Small}).Clicked() {
				if p.style.Offset > -100 {
					p.style.Offset--
					p.apply()
				}
			}
			if action.Button(c, "+", action.ButtonProps{Size: theme.Small}).Clicked() {
				if p.style.Offset < 100 {
					p.style.Offset++
					p.apply()
				}
			}
		})
	})
}

// apply 应用样式（持久化 + 实时生效）。
func (p *SubtitleStylePanel) apply() {
	// 持久化到设置
	_ = p.settings.SetSubtitleStyle(context.Background(), p.style)
	// 实时应用到播放
	_ = p.svc.ApplySubtitleStyle(context.Background(), p.style)
}

package playervideo

import (
	"context"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/settings"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// SubtitleStylePanel 字幕样式设置面板（FR-15）：Modal 弹窗内调整。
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

// View 渲染字幕样式按钮（Modal 弹窗在点击后显示）。
func (p *SubtitleStylePanel) View(c *ui.Context) {
	loc := locales.In(c.Locale())

	if action.Button(c, loc.SubtitleStyle(), action.ButtonProps{Size: theme.Small}).Clicked() {
		p.open = true
	}

	if p.open {
		feedback.Modal(c, &p.open, feedback.ModalProps{
			Title: loc.SubtitleStyle(),
		}, func() {
			ui.Column(c).Gap(12).Children(func() {
				p.renderFields(c, loc)
			})
		})
	}
}

// renderFields 渲染样式调整字段。
func (p *SubtitleStylePanel) renderFields(c *ui.Context, loc locales.Messages) {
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

	// 颜色（预设颜色选择）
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
}

// apply 应用样式（持久化 + 实时生效）。
func (p *SubtitleStylePanel) apply() {
	_ = p.settings.SetSubtitleStyle(context.Background(), p.style)
	_ = p.svc.ApplySubtitleStyle(context.Background(), p.style)
}

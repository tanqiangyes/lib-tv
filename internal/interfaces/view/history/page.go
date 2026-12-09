package history

import (
	"context"
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// Page 最近播放页面。
type Page struct {
	libSvc  *service.LibraryService
	playSvc *service.PlaybackService

	items []media.MediaItem
	clear bool // 确认清空弹窗
}

// NewPage 创建最近播放页面。
func NewPage(libSvc *service.LibraryService, playSvc *service.PlaybackService) *Page {
	return &Page{
		libSvc:  libSvc,
		playSvc: playSvc,
	}
}

// View 渲染页面。
func (p *Page) View(c *ui.Context) {
	tk := theme.TokensOf(c)
	m := locales.In(c.Locale())

	// 加载历史记录
	p.load()

	ui.Column(c).Fill().Gap(16).Padding(16).Children(func() {
		// 标题和清空按钮
		ui.Row(c).Gap(16).Children(func() {
			ui.Text(c, "最近播放").FontSize(20).FontWeight(600)
			if action.Button(c, m.HistoryClear(), action.ButtonProps{}).Clicked() {
				p.clear = true
			}
		})

		// 内容区
		if len(p.items) == 0 {
			p.renderEmpty(c, m, tk)
		} else {
			p.renderList(c, m, tk)
		}
	})

	// 确认清空弹窗
	if p.clear {
		p.renderConfirm(c, m, tk)
	}
}

// load 加载历史记录。
func (p *Page) load() {
	items, err := p.libSvc.History(context.Background(), 100)
	if err == nil {
		p.items = items
	}
}

// renderList 渲染历史列表。
func (p *Page) renderList(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Gap(8).Children(func() {
		for _, item := range p.items {
			p.renderItem(c, item, m, tk)
		}
	})
}

// renderItem 渲染历史条目。
func (p *Page) renderItem(c *ui.Context, item media.MediaItem, m locales.Messages, tk *theme.Tokens) {
	ui.Row(c).Gap(16).Padding(12).Radius(8).Background(tk.BgContainer).Children(func() {
		// 封面占位
		ui.Box(c).Size(60, 60).Radius(4).Background(tk.FillTertiary)

		// 信息
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Text(c, item.Title).FontSize(14).FontWeight(500).MaxLines(1)
			subtitle := ""
			if item.Artist != nil && *item.Artist != "" {
				subtitle = *item.Artist
			} else if item.Duration > 0 {
				subtitle = formatDuration(item.Duration)
			}
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(12).TextColor(tk.TextSecondary).MaxLines(1)
			}
		})

		// 播放按钮
		if action.Button(c, m.HistoryPlay(), action.ButtonProps{Variant: action.Filled}).Clicked() {
			p.play(item)
		}
	})
}

// renderEmpty 渲染空态。
func (p *Page) renderEmpty(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Fill().Center().Gap(16).Children(func() {
		display.Empty(c, display.EmptyProps{
			Icon:        lucide.History(),
			Title:       m.HistoryEmpty(),
			Description: "",
		})
	})
}

// renderConfirm 渲染确认弹窗。
func (p *Page) renderConfirm(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	feedback.Modal(c, &p.clear, feedback.ModalProps{
		Title: m.HistoryClear(),
	}, func() {
		ui.Column(c).Gap(16).Children(func() {
			ui.Text(c, m.HistoryConfirm())
			ui.Row(c).Gap(8).Children(func() {
				if action.Button(c, "确定", action.ButtonProps{Variant: action.Primary}).Clicked() {
					p.confirmClear()
				}
				if action.Button(c, "取消", action.ButtonProps{}).Clicked() {
					p.clear = false
				}
			})
		})
	})
}

// confirmClear 确认清空。
func (p *Page) confirmClear() {
	if err := p.libSvc.ClearHistory(context.Background()); err == nil {
		p.items = []media.MediaItem{}
		p.clear = false
	}
}

// play 播放媒体。
func (p *Page) play(item media.MediaItem) {
	track := playback.Track{
		Source: media.Source{
			URL:  item.Path,
			Kind: item.Kind,
		},
		Title: item.Title,
	}
	p.playSvc.PlayTrack(context.Background(), track)
}

// formatDuration 格式化时长。
func formatDuration(d interface{ Seconds() float64 }) string {
	sec := d.Seconds()
	min := int(sec) / 60
	sec = sec - float64(min*60)
	return fmt.Sprintf("%d:%02.0f", min, sec)
}

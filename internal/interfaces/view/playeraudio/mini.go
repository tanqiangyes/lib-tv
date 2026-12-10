package playeraudio

import (
	"context"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
)

// MiniWindow 迷你播放窗口（FR-30）。
type MiniWindow struct {
	svc       *service.PlaybackService
	win       *mygo.Window
	open      bool
	onRestore func()
}

// NewMiniWindow 创建迷你窗口。
func NewMiniWindow(svc *service.PlaybackService, onRestore func()) *MiniWindow {
	return &MiniWindow{
		svc:       svc,
		onRestore: onRestore,
	}
}

// Show 打开迷你窗口（共享同一 PlaybackService，播放不中断）。
func (m *MiniWindow) Show() {
	if m.open {
		return
	}
	m.open = true

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "LibTV Mini",
			Width:   420,
			Height:  120,
			Content: ui.View(m.view),
		})
	})
}

// Close 关闭迷你窗口（还原完整模式）。
func (m *MiniWindow) Close() {
	if !m.open {
		return
	}
	m.open = false
	if m.onRestore != nil {
		m.onRestore()
	}
}

// IsOpen 迷你窗口是否打开。
func (m *MiniWindow) IsOpen() bool { return m.open }

// view 迷你窗口视图。
func (m *MiniWindow) view(c *ui.Context) {
	theme.Apply(c)
	tk := theme.TokensOf(c)

	ui.Column(c).Fill().Background(tk.BgContainer).Children(func() {
		ui.Row(c).Fill().Padding(8, 12).Gap(12).AlignItems(ui.Center).Children(func() {
			// 封面占位
			ui.Box(c).Size(64, 64).Radius(4).Background(tk.FillTertiary)

			// 信息和控制
			ui.Column(c).Grow(1).Gap(8).Children(func() {
				cur, ok := m.svc.Current()
				title := ""
				if ok {
					title = cur.Title
				}
				ui.Text(c, title).FontSize(14).FontWeight(500).MaxLines(1)
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					// 上一曲
					if action.ActionIcon(c, lucide.SkipBack(), action.ActionIconProps{Size: theme.Small}).Clicked() {
						_ = m.svc.Prev(context.Background())
					}
					// 播放/暂停
					icon := lucide.Play()
					if m.svc.State() == playback.StatePlaying {
						icon = lucide.Pause()
					}
					if action.ActionIcon(c, icon, action.ActionIconProps{Size: theme.Small}).Clicked() {
						_ = m.svc.Toggle(context.Background())
					}
					// 下一曲
					if action.ActionIcon(c, lucide.SkipForward(), action.ActionIconProps{Size: theme.Small}).Clicked() {
						_ = m.svc.Next(context.Background())
					}
				})
			})

			// 还原按钮
			if action.ActionIcon(c, lucide.Maximize2(), action.ActionIconProps{
				Size: theme.Small, Title: "还原",
			}).Clicked() {
				m.Close()
			}
		})
	})
}

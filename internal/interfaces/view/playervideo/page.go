// Package playervideo 视频播放页（#029 MVP）：wid 子窗口画面 + 底部控制条。
//
// 画面经 Win32 子窗口叠加（surface_windows.go），控制条由 MyGo 绘制在底边留白区。
// 事件消费与表面布局在 FrameTick 中随渲染循环执行。
package playervideo

import (
	"context"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// 布局常量（主窗口客户区坐标）。
const (
	titleBarHeight = 40
	controlStrip   = 72
)

// Page 视频播放页。
type Page struct {
	svc *service.PlaybackService
	win *mygo.Window
	sub <-chan playback.Event

	surface *videoSurface

	// 帧间 UI 状态
	title      string
	playing    bool
	hasFile    bool
	posSec     float64
	durSec     float64
	sliderPos  float64 // 进度条值 0-100（事件与用户拖拽共用）
	syncedPos  float64 // 最近一次已同步/已 seek 的进度值
	volume     float64 // 音量条 0-100
	lastVolume float64
	opening    bool

	// OnClose 点击关闭按钮的回调（app 层导航回媒体库），可为 nil。
	OnClose func()
}

// NewPage 构造视频页并订阅播放事件。
func NewPage(svc *service.PlaybackService) *Page {
	return &Page{
		svc:    svc,
		sub:    svc.Subscribe(),
		volume: 100,
	}
}

// SetWindow 注入主窗口（WhenReady 后由组合根调用，NativeHandle 可用）。
func (p *Page) SetWindow(win *mygo.Window) { p.win = win }

// OpenFile 异步打开文件对话框并播放所选视频（对话框阻塞，须离开渲染线程）。
func (p *Page) OpenFile() {
	if p.opening {
		return
	}
	p.opening = true
	go func() {
		defer func() { p.opening = false }()
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:    locales.In(mygo.App.Locale()).PlayerOpenFile(),
			Filters:  []mygo.FileFilter{{Name: "Video", Extensions: []string{"mp4", "mkv", "webm", "mov", "avi", "flv"}}},
			Multiple: false,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		p.playFile(paths[0])
	}()
}

// playFile 绑定表面并加载播放。
func (p *Page) playFile(path string) {
	if err := p.ensureSurface(); err != nil {
		return
	}
	ctx := context.Background()
	_ = p.svc.PlayTrack(ctx, playback.Track{
		Source: media.Source{URL: path, Kind: media.KindVideo},
		Title:  filepath.Base(path),
	})
	p.title = filepath.Base(path)
	p.hasFile = true
	p.posSec, p.durSec, p.sliderPos, p.syncedPos = 0, 0, 0, 0
}

// ensureSurface 惰性创建子窗口表面并绑定引擎。
func (p *Page) ensureSurface() error {
	if p.surface != nil {
		return nil
	}
	if p.win == nil {
		return errors.New("window not ready")
	}
	s, err := newVideoSurface(p.win.NativeHandle())
	if err != nil {
		return err
	}
	p.surface = s
	return p.svc.Attach(context.Background(), s)
}

// View 渲染页面：无文件时显示空态 + 打开入口；有文件时渲染底部控制条
// （画面由 Win32 子窗口叠加在控制条上方区域）。
func (p *Page) View(c *ui.Context) {
	tk := theme.TokensOf(c)
	m := locales.In(c.Locale())

	if !p.hasFile {
		ui.Column(c).Fill().Center().Gap(24).Children(func() {
			display.Empty(c, display.EmptyProps{
				Icon:        lucide.Film(),
				Title:       m.EmptyPlayerVideoTitle(),
				Description: m.EmptyPlayerVideoHint(),
			})
			if action.Button(c, m.PlayerOpenFile(), action.ButtonProps{Variant: action.Primary}).Clicked() {
				p.OpenFile()
			}
		})
		return
	}

	// 画面区（子窗口覆盖此区域；MyGo 绘制深色底避免残影）
	ui.Column(c).Fill().Children(func() {
		ui.Box(c).Grow(1).Basis(0).MinHeight(0).Background(ui.Hex("#000000"))
		// 控制条
		ui.Row(c).Shrink(0).Height(controlStrip).Padding(0, 16).Gap(12).
			AlignItems(ui.Center).Background(tk.BgContainer).Children(func() {
			// 播放/暂停
			icon, tip := lucide.Pause(), m.PlayerPause()
			if !p.playing {
				icon, tip = lucide.Play(), m.PlayerPlay()
			}
			if action.ActionIcon(c, icon, action.ActionIconProps{Size: theme.Small, Title: tip}).Clicked() {
				_ = p.svc.Toggle(context.Background())
			}
			// ±10s
			if action.ActionIcon(c, lucide.RotateCcw(), action.ActionIconProps{Size: theme.Small, Title: m.PlayerBack10s()}).Clicked() {
				p.seekRelative(-10)
			}
			if action.ActionIcon(c, lucide.RotateCw(), action.ActionIconProps{Size: theme.Small, Title: m.PlayerForward10s()}).Clicked() {
				p.seekRelative(10)
			}
			// 进度条
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(func() {
				choice.Slider(c, &p.sliderPos, choice.SliderProps{Min: 0, Max: 100, Step: 0.5})
				ui.Text(c, p.timeLabel()).FontSize(12).TextColor(tk.TextSecondary)
			})
			// 音量
			ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Width(160).Children(func() {
				ui.Icon(c, lucide.Volume2()).FontSize(16).TextColor(tk.TextSecondary)
				choice.Slider(c, &p.volume, choice.SliderProps{Min: 0, Max: 100, Step: 1})
			})
			// 关闭（返回媒体库）
			if action.ActionIcon(c, lucide.X(), action.ActionIconProps{Size: theme.Small, Title: m.PlayerClose()}).Clicked() {
				_ = p.svc.Stop(context.Background())
				if p.OnClose != nil {
					p.OnClose()
				}
			}
		})
	})
}

// FrameTick 每帧调用：消费事件、同步表面布局、检测滑杆拖拽。
func (p *Page) FrameTick(active bool) {
	// 1. 事件消费（非阻塞）
	for done := false; !done; {
		select {
		case ev := <-p.sub:
			switch ev.State {
			case playback.StatePlaying:
				p.playing = true
			case playback.StatePaused, playback.StateIdle:
				p.playing = false
			}
			if ev.Duration > 0 {
				p.durSec = ev.Duration.Seconds()
			}
			p.posSec = ev.Position.Seconds()
		default:
			done = true
		}
	}

	// 2. 进度条：用户拖拽（偏离同步值）→ seek；否则跟随播放位置
	if p.durSec > 0 {
		posPct := p.posSec / p.durSec * 100
		if math.Abs(p.sliderPos-p.syncedPos) > 0.5 {
			p.seekToPercent(p.sliderPos)
		} else if math.Abs(posPct-p.syncedPos) > 0.5 {
			p.sliderPos = posPct
			p.syncedPos = posPct
		}
	}

	// 3. 音量条：用户拖拽检测 → SetVolume
	if math.Abs(p.volume-p.lastVolume) >= 1 {
		_ = p.svc.SetVolume(context.Background(), int(math.Round(p.volume)))
		p.lastVolume = p.volume
	}

	// 4. 表面可见性与布局（仅视频路由激活时显示）
	if p.surface == nil {
		return
	}
	if !active || !p.hasFile {
		p.surface.Hide()
		return
	}
	p.surface.Show()
	r := p.surface.clientRect()
	h := r.Bottom - r.Top - titleBarHeight - controlStrip - 8
	if h < 100 {
		h = 100
	}
	p.surface.MoveTo(0, titleBarHeight, r.Right-r.Left, h)
}

// seekRelative 相对当前进度快进/快退（秒，FR-9 的 ±10s）。
func (p *Page) seekRelative(delta float64) {
	target := p.posSec + delta
	if target < 0 {
		target = 0
	}
	if p.durSec > 0 && target > p.durSec {
		target = p.durSec
	}
	p.seekToPercent(target / p.durSec * 100)
}

func (p *Page) seekToPercent(pct float64) {
	pct = math.Max(0, math.Min(100, pct))
	p.syncedPos = pct
	p.sliderPos = pct
	_ = p.svc.Seek(context.Background(), time.Duration(pct/100*p.durSec*float64(time.Second)))
}

// timeLabel 当前时间/总时长（mm:ss / mm:ss）。
func (p *Page) timeLabel() string {
	return formatTime(p.posSec) + " / " + formatTime(p.durSec)
}

func formatTime(sec float64) string {
	total := int(sec)
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

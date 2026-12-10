package playeraudio

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
	"github.com/tanqiangyes/lib-tv/internal/domain/settings"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// Page 音频播放页。
type Page struct {
	svc      *service.PlaybackService
	settings *service.SettingsService
	sub      <-chan playback.Event

	// 帧间 UI 状态
	title      string
	playing    bool
	posSec     float64
	durSec     float64
	sliderPos  float64 // 进度条值 0-100（事件与用户拖拽共用）
	syncedPos  float64 // 最近一次已同步/已 seek 的进度值
	volume     float64 // 音量条 0-100
	lastVolume float64
	muted      bool
	speed      float64
	speedSel   string // 倍速 Select 绑定值（speedKey 格式）

	// 歌词
	lyricsView *LyricsView

	// 均衡器
	eqPanel *EqualizerPanel

	// 迷你模式
	miniWindow *MiniWindow
}

// NewPage 构造音频播放页：订阅播放事件，倍速取设置默认值。
func NewPage(svc *service.PlaybackService, settingsSvc *service.SettingsService) *Page {
	speed := settingsSvc.Snapshot().DefaultSpeed
	return &Page{
		svc:        svc,
		settings:   settingsSvc,
		sub:        svc.Subscribe(),
		volume:     100,
		lastVolume: 100,
		speed:      speed,
		speedSel:   speedKey(speed),
		lyricsView: NewLyricsView(func(t time.Duration) {
			_ = svc.Seek(context.Background(), t)
		}),
		eqPanel: NewEqualizerPanel(svc),
		miniWindow: NewMiniWindow(svc, func() {
			// 还原：无操作（完整模式始终存在）
		}),
	}
}

// View 渲染页面：大封面 + 控制条 + 歌词区。
func (p *Page) View(c *ui.Context) {
	tk := theme.TokensOf(c)
	m := locales.In(c.Locale())

	// 大封面（简化：占位）
	ui.Box(c).Size(300, 300).Radius(8).Background(tk.FillTertiary)

	// 控制条
	p.renderControls(c, m, tk)

	// 歌词区
	p.lyricsView.View(c)
}

// renderControls 渲染控制条。
func (p *Page) renderControls(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Row(c).Shrink(0).Height(72).Padding(0, 16).Gap(12).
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
		// 进度条 + 时间
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(func() {
			choice.Slider(c, &p.sliderPos, choice.SliderProps{Min: 0, Max: 100, Step: 0.5})
			ui.Text(c, p.timeLabel()).FontSize(12).TextColor(tk.TextSecondary)
		})
		// 音量条 + 静音
		if action.ActionIcon(c, muteIcon(p.muted)(), action.ActionIconProps{
			Size: theme.Small, Title: muteTip(p.muted, m),
		}).Clicked() {
			p.muted = !p.muted
			_ = p.svc.SetMute(context.Background(), p.muted)
		}
		ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Width(140).Children(func() {
			choice.Slider(c, &p.volume, choice.SliderProps{Min: 0, Max: 100, Step: 1})
		})
		// 倍速档位
		ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Width(120).Children(func() {
			field.Select(c, &p.speedSel, field.SelectProps{Options: p.speedOptions()})
		})
		// 均衡器（FR-17）
		p.eqPanel.View(c)
		// 迷你模式（FR-30）
		if action.ActionIcon(c, lucide.Minimize2(), action.ActionIconProps{
			Size: theme.Small, Title: "迷你模式",
		}).Clicked() {
			p.miniWindow.Show()
		}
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
			// 更新歌词位置
			p.lyricsView.SetPosition(p.posSec)
			// 更新歌词
			p.lyricsView.SetLyrics(p.svc.Lyrics())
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

	// 4. 倍速：档位变更 → SetSpeed + 持久化默认倍速
	if v, err := strconv.ParseFloat(p.speedSel, 64); err == nil && math.Abs(v-p.speed) > 0.001 {
		ctx := context.Background()
		if err := p.svc.SetSpeed(ctx, v); err == nil && p.settings != nil {
			_ = p.settings.SetDefaultSpeed(ctx, v)
		}
		p.speed = v
	}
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

// speedOptions 倍速档位选项（settings.Speeds，FR-10）。
func (p *Page) speedOptions() []field.SelectOption {
	opts := make([]field.SelectOption, 0, len(settings.Speeds))
	for _, v := range settings.Speeds {
		opts = append(opts, field.SelectOption{Value: speedKey(v), Label: speedLabel(v)})
	}
	return opts
}

// timeLabel 当前时间/总时长（mm:ss / mm:ss）。
func (p *Page) timeLabel() string {
	return formatTimeSec(p.posSec) + " / " + formatTimeSec(p.durSec)
}

// formatTimeSec 格式化时间（mm:ss）。
func formatTimeSec(sec float64) string {
	total := int(sec)
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

// speedKey 倍速键。
func speedKey(v float64) string {
	return fmt.Sprintf("%v", v)
}

// speedLabel 倍速标签。
func speedLabel(v float64) string {
	return fmt.Sprintf("%s×", strconv.FormatFloat(v, 'f', -1, 64))
}

// muteIcon 静音图标。
func muteIcon(muted bool) func() *ui.SVG {
	if muted {
		return lucide.VolumeX
	}
	return lucide.Volume2
}

// muteTip 静音提示。
func muteTip(muted bool, m locales.Messages) string {
	if muted {
		return m.PlayerUnmute()
	}
	return m.PlayerMute()
}

package playeraudio

import (
	"context"
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// EqualizerPanel 均衡器面板（FR-17）。
type EqualizerPanel struct {
	svc     *service.PlaybackService
	preset  string      // 当前预设名
	bands   [10]float64 // 10 段增益（dB）
	capable bool        // 引擎是否支持
	open    bool
}

// NewEqualizerPanel 创建均衡器面板。
func NewEqualizerPanel(svc *service.PlaybackService) *EqualizerPanel {
	// 默认平坦预设
	bands := [10]float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	return &EqualizerPanel{
		svc:     svc,
		preset:  "flat",
		bands:   bands,
		capable: svc.Capabilities().Equalizer,
	}
}

// View 渲染均衡器面板。
func (p *EqualizerPanel) View(c *ui.Context) {
	loc := locales.In(c.Locale())
	tk := theme.TokensOf(c)

	if !p.capable {
		// 能力降级：置灰显示
		ui.Row(c).Gap(8).Children(func() {
			if action.Button(c, loc.Equalizer(), action.ButtonProps{Variant: action.Text}).Clicked() {
				// 无操作
			}
		})
		return
	}

	// 均衡器按钮
	if action.Button(c, loc.Equalizer(), action.ButtonProps{Size: theme.Small}).Clicked() {
		p.open = true
	}

	// 弹出面板
	if p.open {
		p.renderPanel(c, loc, tk)
	}
}

// renderPanel 渲染均衡器设置面板。
func (p *EqualizerPanel) renderPanel(c *ui.Context, loc locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Gap(12).Padding(12).Children(func() {
		// 预设选择
		ui.Text(c, loc.EqualizerPreset()+": "+p.preset)
		ui.Row(c).Gap(8).Children(func() {
			presets := []string{"flat", "pop", "rock", "classical", "jazz", "vocal", "bass_boost"}
			for _, preset := range presets {
				if action.Button(c, preset, action.ButtonProps{Size: theme.Small}).Clicked() {
					p.applyPreset(preset)
				}
			}
		})

		// 10 段滑杆
		for i := 0; i < 10; i++ {
			freq := playback.EQFrequencies[i]
			ui.Row(c).Gap(8).Children(func() {
				ui.Text(c, fmt.Sprintf("%.0f Hz", freq)).FontSize(12).Width(60)
				choice.Slider(c, &p.bands[i], choice.SliderProps{
					Min: -12, Max: 12, Step: 0.5,
				})
				ui.Text(c, fmt.Sprintf("%.1f dB", p.bands[i])).FontSize(12).Width(50)
			})
		}

		// 应用按钮
		if action.Button(c, loc.EqualizerApply(), action.ButtonProps{Variant: action.Primary}).Clicked() {
			p.apply()
		}
	})
}

// applyPreset 应用预设。
func (p *EqualizerPanel) applyPreset(name string) {
	p.preset = name
	preset := getPreset(name)
	p.bands = preset.Bands
	p.apply()
}

// apply 应用均衡器（调用 engine SetEqualizer）。
func (p *EqualizerPanel) apply() {
	preset := playback.EqualizerPreset{
		Name:  p.preset,
		Bands: p.bands,
	}
	_ = p.svc.SetEqualizer(context.Background(), preset)
}

// getPreset 获取预设。
func getPreset(name string) playback.EqualizerPreset {
	switch name {
	case "flat":
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}}
	case "pop":
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{0, 0, 0, 2, 4, 6, 6, 4, 2, 0}}
	case "rock":
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{0, 0, 0, 0, 0, 0, 0, 2, 4, 6}}
	case "classical":
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}}
	case "jazz":
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{0, 0, 0, 0, 0, 2, 4, 2, 0, 0}}
	case "vocal":
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}}
	case "bass_boost":
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{6, 8, 8, 6, 4, 2, 0, 0, 0, 0}}
	default:
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}}
	}
}

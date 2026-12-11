package playeraudio

import (
	"context"
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/viewmodel"
)

// EqualizerPanel 均衡器面板（FR-17）：Modal 弹窗内 10 段滑杆 + 预设。
type EqualizerPanel struct {
	svc     *service.PlaybackService
	preset  string
	bands   [10]float64
	capable bool
	modal   bool
}

// NewEqualizerPanel 创建均衡器面板。
func NewEqualizerPanel(svc *service.PlaybackService) *EqualizerPanel {
	return &EqualizerPanel{
		svc:     svc,
		preset:  "flat",
		capable: svc.Capabilities().Equalizer,
	}
}

// View 渲染均衡器按钮（Modal 在按钮点击后弹出）。
func (p *EqualizerPanel) View(c *ui.Context) {
	loc := locales.In(c.Locale())

	if !p.capable {
		// 能力降级：置灰显示（SPEC §6.2）
		ui.Row(c).Shrink(0).Children(func() {
			if action.Button(c, loc.Equalizer(), action.ButtonProps{Variant: action.Text}).Clicked() {
				// 无操作
			}
		})
		return
	}

	// 均衡器按钮
	if action.Button(c, loc.Equalizer(), action.ButtonProps{Size: theme.Small}).Clicked() {
		p.modal = true
	}

	// Modal 弹窗（独立渲染，不影响控制条布局）
	if p.modal {
		feedback.Modal(c, &p.modal, feedback.ModalProps{
			Title: loc.Equalizer() + " — " + p.preset,
		}, func() {
			ui.Column(c).Gap(8).Children(func() {
				// 预设按钮行
				ui.Row(c).Gap(6).Children(func() {
					for _, preset := range []string{"flat", "pop", "rock", "classical", "jazz", "vocal", "bass_boost"} {
						pn := preset
						if action.Button(c, pn, action.ButtonProps{Size: theme.Small}).Clicked() {
							p.applyPreset(pn)
						}
					}
				})

				// 10 段滑杆
				for i := 0; i < 10; i++ {
					freq := playback.EQFrequencies[i]
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, fmt.Sprintf("%.0f Hz", freq)).FontSize(12).Width(60)
						choice.Slider(c, &p.bands[i], choice.SliderProps{
							Min:  playback.EQMinGain,
							Max:  playback.EQMaxGain,
							Step: 0.5,
						})
						ui.Text(c, fmt.Sprintf("%.1f dB", p.bands[i])).FontSize(12).Width(50)
					})
				}

				// 应用按钮（apply 后关闭弹窗 + Toast 反馈）
				if action.Button(c, loc.EqualizerApply(), action.ButtonProps{Variant: action.Primary}).Clicked() {
					p.apply()
					p.modal = false
					if bus := viewmodel.Bus(); bus != nil {
						bus.PublishSuccess("均衡器已应用")
					}
				}
			})
		})
	}
}

// applyPreset 应用预设。
func (p *EqualizerPanel) applyPreset(name string) {
	p.preset = name
	p.bands = getPreset(name).Bands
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
	case "pop":
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{0, 0, 0, 2, 4, 6, 6, 4, 2, 0}}
	case "rock":
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{0, 0, 0, 0, 0, 0, 0, 2, 4, 6}}
	case "jazz":
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{0, 0, 0, 0, 0, 2, 4, 2, 0, 0}}
	case "bass_boost":
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{6, 8, 8, 6, 4, 2, 0, 0, 0, 0}}
	default: // flat / classical / vocal
		return playback.EqualizerPreset{Name: name, Bands: [10]float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}}
	}
}

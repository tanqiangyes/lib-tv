package playback

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
)

// VideoSurface 是视频画面呈现目标（P0 spike #26 决定具体实现方式）。
// 纯音频播放传 NoSurface（nil 语义由适配器处理：无画面输出）。
type VideoSurface interface {
	// Handle 返回原生窗口句柄（Windows: HWND）；0 表示由适配器自行创建/解释。
	Handle() uintptr
	// Size 返回表面像素尺寸。
	Size() (width, height int)
}

// NoSurface 是"无画面"表面（纯音频）。
type NoSurface struct{}

func (NoSurface) Handle() uintptr           { return 0 }
func (NoSurface) Size() (width, height int) { return 0, 0 }

// Capabilities 引擎能力契约（不支持的能力由 UI 显式降级，SPEC §6.2）。
type Capabilities struct {
	Equalizer      bool // lavfi equalizer 音频滤镜链
	SubtitleRender bool // 字幕渲染（sub-add + 样式属性）
	HardwareDecode bool // 硬件解码（hwdec）
	Thumbnail      bool // 截帧能力（可用于缩略图生成）
}

// EQFrequencies 均衡器 10 段频点（Hz，FR-17）。
var EQFrequencies = [10]float64{31, 62, 125, 250, 500, 1000, 2000, 4000, 8000, 16000}

// EQMaxGain 单段增益上下限（dB）。
const (
	EQMinGain = -12.0
	EQMaxGain = 12.0
)

// EqualizerPreset 均衡器预设：10 段增益（dB）。
type EqualizerPreset struct {
	Name  string
	Bands [10]float64
}

// Validate 校验预设：10 段增益都在 [-12, +12] 内。
func (p EqualizerPreset) Validate() error {
	for i, g := range p.Bands {
		if g < EQMinGain || g > EQMaxGain {
			return errors.New("band " + strconv.FormatFloat(EQFrequencies[i], 'f', -1, 64) +
				"Hz gain " + strconv.FormatFloat(g, 'f', -1, 64) + "dB out of range [-12, +12]")
		}
	}
	return nil
}

// Engine 是播放引擎端口（infrastructure/engine/mpv 实现；FakeEngine 供测试）。
// 实现约束：命令由实现内部串行化；事件经 Events() channel 上抛，由 application 单 goroutine 消费。
type Engine interface {
	// Attach 绑定视频输出表面（切换窗口/迷你模式时重新 Attach，播放不中断）。
	Attach(ctx context.Context, surface VideoSurface) error
	// Load 加载媒体源，startAt 为起始位置（续播）。
	Load(ctx context.Context, src media.Source, startAt time.Duration) error
	Play() error
	Pause() error
	Toggle() error
	Stop() error
	Seek(pos time.Duration) error
	Position() (time.Duration, error)
	Duration() (time.Duration, error)
	// SetVolume 音量 0-100（FR-12），越界返回错误。
	SetVolume(pct int) error
	SetMute(muted bool) error
	SetSpeed(x float64) error
	SetEqualizer(p EqualizerPreset) error
	ClearEqualizer() error
	// AddSubtitle 加载外挂字幕；autoSelect=true 时立即选为当前轨道（FR-14）。
	AddSubtitle(ctx context.Context, path string, autoSelect bool) error
	ClearSubtitles() error
	Capabilities() Capabilities
	// Events 引擎原始事件流（适配器事件泵输出）。
	Events() <-chan RawEvent
	Close() error
}

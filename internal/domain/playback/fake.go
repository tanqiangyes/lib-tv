package playback

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
)

// FakeEngine 是 Engine 的内存实现：application 层单测用（无需 libmpv）。
// 通过 Emit 注入原始事件模拟引擎行为；命令记录状态供断言。
type FakeEngine struct {
	mu       sync.Mutex
	events   chan RawEvent
	attached []VideoSurface
	last     *media.Source
	startAt  time.Duration
	volume   int
	muted    bool
	speed    float64
	seekTo   time.Duration
	eq       *EqualizerPreset
	subs     []string
	caps     Capabilities
	closed   bool
}

// NewFakeEngine 构造事件缓冲容量 buf 的 fake 引擎。
func NewFakeEngine(buf int) *FakeEngine {
	if buf <= 0 {
		buf = 64
	}
	return &FakeEngine{events: make(chan RawEvent, buf), volume: 100, speed: 1.0, caps: Capabilities{Equalizer: true, SubtitleRender: true}}
}

// --- Engine 接口实现 ---

func (f *FakeEngine) Attach(ctx context.Context, surface VideoSurface) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.attached = append(f.attached, surface)
	return nil
}

func (f *FakeEngine) Load(ctx context.Context, src media.Source, startAt time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return errors.New("engine closed")
	}
	if !src.Valid() {
		return errors.New("invalid source")
	}
	f.last = &src
	f.startAt = startAt
	return nil
}

func (f *FakeEngine) Play() error   { return nil }
func (f *FakeEngine) Pause() error  { return nil }
func (f *FakeEngine) Toggle() error { return nil }
func (f *FakeEngine) Stop() error   { return nil }

func (f *FakeEngine) Seek(pos time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if pos < 0 {
		return errors.New("negative seek")
	}
	f.seekTo = pos
	return nil
}

func (f *FakeEngine) Position() (time.Duration, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.seekTo, nil
}

func (f *FakeEngine) Duration() (time.Duration, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return 0, nil
}

func (f *FakeEngine) SetVolume(pct int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if pct < 0 || pct > 100 {
		return errors.New("volume out of range [0, 100]")
	}
	f.volume = pct
	return nil
}

func (f *FakeEngine) SetMute(muted bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.muted = muted
	return nil
}

func (f *FakeEngine) SetSpeed(x float64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if x <= 0 {
		return errors.New("speed must be positive")
	}
	f.speed = x
	return nil
}

func (f *FakeEngine) SetEqualizer(p EqualizerPreset) error {
	if err := p.Validate(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.eq = &p
	return nil
}

func (f *FakeEngine) ClearEqualizer() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.eq = nil
	return nil
}

func (f *FakeEngine) AddSubtitle(ctx context.Context, path string, autoSelect bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.subs = append(f.subs, path)
	return nil
}

func (f *FakeEngine) ClearSubtitles() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.subs = nil
	return nil
}

func (f *FakeEngine) Capabilities() Capabilities {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.caps
}

func (f *FakeEngine) Events() <-chan RawEvent { return f.events }

func (f *FakeEngine) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

// --- 测试辅助 ---

// Emit 注入一个原始事件（缓冲满时丢弃，避免测试死锁）。
func (f *FakeEngine) Emit(ev RawEvent) {
	select {
	case f.events <- ev:
	default:
	}
}

// LastSource 返回最近 Load 的源副本；未加载过返回 false。
func (f *FakeEngine) LastSource() (media.Source, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.last == nil {
		return media.Source{}, false
	}
	return *f.last, true
}

// Volume 返回当前音量。
func (f *FakeEngine) Volume() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.volume
}

// AttachCount 返回 Attach 调用次数（迷你模式重新绑定断言用）。
func (f *FakeEngine) AttachCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.attached)
}

// SubtitleCount 返回已加载字幕数。
func (f *FakeEngine) SubtitleCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.subs)
}

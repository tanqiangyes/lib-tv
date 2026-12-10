// Package mpv 实现 playback.Engine 端口：libmpv 适配器（go-mpv 绑定，purego 优先）。
//
// 事件模型（SPEC §5.3）：内部事件泵以单 goroutine 调用 WaitEvent，
// 映射 mpv 事件为 domain RawEvent 上抛；进度事件由泵内 250ms 轮询
// time-pos 产生（仅播放中，节流）；命令经 mutex 串行化。
//
// 注意：导入本包即在包 init 阶段动态加载 libmpv-2.dll（缺失则 panic）——
// 运行/测试需 dll 可被发现（exe 同目录、CWD、PATH），见 .gitignore 内 dll 说明。
package mpv

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/gen2brain/go-mpv"
	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
	"github.com/tanqiangyes/lib-tv/internal/infrastructure/engine/mpv/mpvcore"
)

// Engine 是 playback.Engine 的 libmpv 实现。
type Engine struct {
	client *mpv.Mpv
	events chan playback.RawEvent

	mu          sync.Mutex // 命令串行化 + 状态保护
	initialized bool
	closed      bool
	surface     playback.VideoSurface
	eqApplied   bool
	subCount    int

	stop chan struct{}
	done chan struct{}
}

// NewEngine 构造引擎实例（懒初始化：首次 Load 才加载媒体管线，冷启动 ≤2s 保障）。
func NewEngine() *Engine {
	return &Engine{
		events:  make(chan playback.RawEvent, 128),
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
		surface: playback.NoSurface{},
	}
}

// 编译期断言：实现 domain 端口。
var _ playback.Engine = (*Engine)(nil)

// Attach 绑定视频输出表面。
// 首次绑定（未初始化）：记录句柄，初始化时以 wid option 设置；
// 已初始化：运行时改 wid 属性（mpv 支持，画面迁移不中断播放，FR-30 迷你模式依赖）。
func (e *Engine) Attach(ctx context.Context, surface playback.VideoSurface) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return errors.New("engine closed")
	}
	if surface == nil {
		surface = playback.NoSurface{}
	}
	e.surface = surface
	if e.initialized {
		return e.client.SetPropertyString("wid", strconv.FormatUint(uint64(surface.Handle()), 10))
	}
	return nil
}

// ensureInit 懒初始化：预设选项（wid/hwdec/keep-open）→ Initialize → 启动事件泵。
func (e *Engine) ensureInit() error {
	if e.initialized {
		return nil
	}
	c := mpv.New()
	// wid 仅在绑定了真实视频表面时设置（音频播放绝不创建视频窗口——
	// mpv 对带内嵌封面的音频会默认创建视频窗口盖住 MyGo UI，"卡死"假象的根因）
	if h := e.surface.Handle(); h != 0 {
		if err := c.SetPropertyString("wid", strconv.FormatUint(uint64(h), 10)); err != nil {
			return fmt.Errorf("set wid: %w", err)
		}
		_ = c.SetPropertyString("force-window", "yes")
	}
	_ = c.SetPropertyString("audio-display", "no") // 音频文件不创建视频窗口（关键修复）
	_ = c.SetPropertyString("hwdec", "auto-safe")  // 硬解（FR-1 硬解能力）
	_ = c.SetPropertyString("keep-open", "no")     // 播完自然产生 end-file(eof)
	_ = c.SetPropertyString("input-default-bindings", "no")
	_ = c.SetPropertyString("osc", "no")
	if err := c.Initialize(); err != nil {
		return fmt.Errorf("mpv initialize: %w", err)
	}
	e.client = c
	e.initialized = true
	go e.pump()
	return nil
}

// Load 加载媒体源（loadfile replace；startAt>0 时经 start 选项续播，FR-20）。
func (e *Engine) Load(ctx context.Context, src media.Source, startAt time.Duration) error {
	fmt.Println("[engine] Load:", src.URL)
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return errors.New("engine closed")
	}
	if !src.Valid() {
		return errors.New("invalid media source")
	}
	if err := e.ensureInit(); err != nil {
		fmt.Println("[engine] ensureInit 失败:", err)
		return err
	}
	start := "0"
	if startAt > 0 {
		start = "+" + mpvcore.FormatDurationSeconds(startAt)
	}
	if err := e.client.SetPropertyString("start", start); err != nil {
		return fmt.Errorf("set start: %w", err)
	}
	if err := e.client.Command([]string{"loadfile", src.URL, "replace"}); err != nil {
		fmt.Println("[engine] loadfile 失败:", err)
		return fmt.Errorf("loadfile: %w", err)
	}
	fmt.Println("[engine] loadfile 已发出")
	return nil
}

func (e *Engine) Play() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return errors.New("engine not initialized")
	}
	return e.client.SetPropertyString("pause", "no")
}

func (e *Engine) Pause() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return errors.New("engine not initialized")
	}
	return e.client.SetPropertyString("pause", "yes")
}

func (e *Engine) Toggle() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return errors.New("engine not initialized")
	}
	paused, err := e.getFlag("pause")
	if err != nil {
		return err
	}
	if paused {
		return e.client.SetPropertyString("pause", "no")
	}
	return e.client.SetPropertyString("pause", "yes")
}

func (e *Engine) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return nil
	}
	return e.client.Command([]string{"stop"})
}

func (e *Engine) Seek(pos time.Duration) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return errors.New("engine not initialized")
	}
	if pos < 0 {
		return errors.New("negative seek position")
	}
	return e.client.SetProperty("time-pos", mpv.FormatDouble, pos.Seconds())
}

func (e *Engine) Position() (time.Duration, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return 0, errors.New("engine not initialized")
	}
	return e.getDouble("time-pos")
}

func (e *Engine) Duration() (time.Duration, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return 0, errors.New("engine not initialized")
	}
	return e.getDouble("duration")
}

// SetVolume 音量 0-100（FR-12），越界报错。
func (e *Engine) SetVolume(pct int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return errors.New("engine not initialized")
	}
	if !mpvcore.ValidVolume(pct) {
		return fmt.Errorf("volume %d out of range [0, 100]", pct)
	}
	return e.client.SetProperty("volume", mpv.FormatInt64, int64(pct))
}

func (e *Engine) SetMute(muted bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return errors.New("engine not initialized")
	}
	v := "no"
	if muted {
		v = "yes"
	}
	return e.client.SetPropertyString("mute", v)
}

// SetSpeed 播放倍速（application 层负责档位校验，FR-10）。
func (e *Engine) SetSpeed(x float64) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return errors.New("engine not initialized")
	}
	return e.client.SetProperty("speed", mpv.FormatDouble, x)
}

// SetEqualizer 应用均衡器预设（lavfi equalizer 链，FR-17）。
func (e *Engine) SetEqualizer(p playback.EqualizerPreset) error {
	if err := p.Validate(); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return errors.New("engine not initialized")
	}
	if err := e.client.SetPropertyString("af", mpvcore.EqualizerChain(p)); err != nil {
		return err
	}
	e.eqApplied = true
	return nil
}

func (e *Engine) ClearEqualizer() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return errors.New("engine not initialized")
	}
	if err := e.client.SetPropertyString("af", ""); err != nil {
		return err
	}
	e.eqApplied = false
	return nil
}

// AddSubtitle 加载外挂字幕（sub-add；autoSelect → select 立即选用，FR-14）。
func (e *Engine) AddSubtitle(ctx context.Context, path string, autoSelect bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return errors.New("engine not initialized")
	}
	flag := "auto"
	if autoSelect {
		flag = "select"
	}
	if err := e.client.Command([]string{"sub-add", path, flag}); err != nil {
		return fmt.Errorf("sub-add %s: %w", path, err)
	}
	e.subCount++
	return nil
}

func (e *Engine) ClearSubtitles() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized {
		return errors.New("engine not initialized")
	}
	if err := e.client.Command([]string{"sub-remove"}); err != nil {
		return fmt.Errorf("sub-remove: %w", err)
	}
	e.subCount = 0
	return nil
}

func (e *Engine) Capabilities() playback.Capabilities {
	return playback.Capabilities{Equalizer: true, SubtitleRender: true, HardwareDecode: true, Thumbnail: true}
}

func (e *Engine) Events() <-chan playback.RawEvent { return e.events }

// Close 停止事件泵并销毁 mpv 实例。
// 顺序：置 closed → 通知泵退出 → 等泵退出 → 关闭事件通道 → 销毁实例
// （事件通道必须在泵退出后关闭，否则 emit 会 send-on-closed panic）。
func (e *Engine) Close() error {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return nil
	}
	e.closed = true
	close(e.stop)
	client := e.client
	initialized := e.initialized
	e.mu.Unlock()

	<-e.done
	close(e.events)
	if initialized && client != nil {
		client.TerminateDestroy()
	}
	return nil
}

// --- 内部：事件泵与属性读取 ---

// pump 事件泵：WaitEvent 单 goroutine 消费 + 250ms 进度轮询（SPEC §5.3 节流）。
func (e *Engine) pump() {
	defer close(e.done)
	var lastProgress time.Time
	for {
		select {
		case <-e.stop:
			return
		default:
		}
		ev := e.client.WaitEvent(0.05)
		if ev != nil && ev.EventID != mpv.EventNone {
			fmt.Println("[engine][event]", ev.EventID.String())
			e.handleEvent(ev)
		}
		if time.Since(lastProgress) >= 250*time.Millisecond {
			lastProgress = time.Now()
			e.emitProgress()
		}
	}
}

func (e *Engine) handleEvent(ev *mpv.Event) {
	switch ev.EventID {
	case mpv.EventFileLoaded:
		fmt.Println("[engine] 事件: file-loaded（开始播放）")
		e.emit(playback.RawEvent{Type: playback.EventFileLoaded})
	case mpv.EventEnd:
		ef := ev.EndFile()
		fmt.Println("[engine] 事件: end-file reason =", ef.Reason.String(), "error =", ef.Error)
		reason, ok := mpvcore.MapEndReason(uint32(ef.Reason))
		if !ok {
			reason = playback.EndReasonError
		}
		raw := playback.RawEvent{Type: playback.EventEndFile, EndReason: reason}
		if reason == playback.EndReasonError && ef.Error != nil {
			raw.Err = ef.Error
		}
		e.emit(raw)
	case mpv.EventShutdown:
		fmt.Println("[engine] 事件: shutdown")
		e.emit(playback.RawEvent{Type: playback.EventEngineError, Err: errors.New("mpv shutdown")})
	}
}

// emitProgress 播放中每 250ms 上报进度（未在播放/无文件时静默跳过）。
func (e *Engine) emitProgress() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.initialized || e.closed {
		return
	}
	paused, err := e.getFlag("pause")
	if err != nil || paused {
		return
	}
	pos, err := e.getDouble("time-pos")
	if err != nil {
		return
	}
	dur, _ := e.getDouble("duration")
	e.emit(playback.RawEvent{Type: playback.EventProgress, Position: pos, Duration: dur})
}

// --- 锁内辅助（调用方须持有 e.mu）---

func (e *Engine) getDouble(name string) (time.Duration, error) {
	v, err := e.client.GetProperty(name, mpv.FormatDouble)
	if err != nil {
		return 0, err
	}
	f, ok := v.(float64)
	if !ok {
		return 0, fmt.Errorf("property %q: unexpected type %T", name, v)
	}
	if f < 0 {
		f = 0
	}
	return time.Duration(f * float64(time.Second)), nil
}

func (e *Engine) getFlag(name string) (bool, error) {
	v, err := e.client.GetProperty(name, mpv.FormatFlag)
	if err != nil {
		return false, err
	}
	n, ok := v.(int)
	if !ok {
		return false, fmt.Errorf("property %q: unexpected type %T", name, v)
	}
	return n != 0, nil
}

// emit 非阻塞上抛（缓冲满丢弃：UI 消费不及时不阻塞事件泵）。
func (e *Engine) emit(raw playback.RawEvent) {
	select {
	case e.events <- raw:
	default:
	}
}

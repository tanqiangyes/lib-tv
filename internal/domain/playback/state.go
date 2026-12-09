package playback

import (
	"errors"
	"time"
)

// State 播放状态（SPEC §5.3 状态机）。
type State string

const (
	StateIdle    State = "idle"
	StateLoading State = "loading"
	StatePlaying State = "playing"
	StatePaused  State = "paused"
	StateEnded   State = "ended"
	StateError   State = "error"
)

// EventType 引擎原始事件类型（适配器上抛，经 Machine 归一）。
type EventType string

const (
	EventFileLoaded  EventType = "file_loaded"  // mpv FileLoaded：媒体就绪开始播放
	EventPaused      EventType = "paused"       // mpv pause 属性变化
	EventUnpaused    EventType = "unpaused"     // mpv 恢复播放
	EventProgress    EventType = "progress"     // time-pos 节流观察（250ms）
	EventEndFile     EventType = "end_file"     // mpv EndFile（带原因）
	EventEngineError EventType = "engine_error" // mpv 属性/命令错误
)

// EndReason EndFile 的原因。
type EndReason string

const (
	EndReasonEOF   EndReason = "eof"   // 自然播完 → 队列决策
	EndReasonError EndReason = "error" // 播放失败 → Error
	EndReasonStop  EndReason = "stop"  // 主动停止 → Idle
)

// ErrLoadingTimeout Loading 超时（30s，SPEC §5.3）。
var ErrLoadingTimeout = errors.New("loading timeout (30s)")

// LoadingTimeout Loading 状态的容忍时长。
const LoadingTimeout = 30 * time.Second

// RawEvent 是引擎适配器上抛的原始事件。
type RawEvent struct {
	Type      EventType
	Position  time.Duration
	Duration  time.Duration
	EndReason EndReason
	Err       error // EventEngineError / EndReasonError 时非 nil
}

// Event 是归一后的播放事件（application/UI 消费）。
type Event struct {
	State    State
	Position time.Duration
	Duration time.Duration
	Err      error // State == StateError 时非 nil
}

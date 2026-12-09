package playback

import "time"

// Machine 将引擎原始事件归一为播放状态（SPEC §5.3）。
//
// 非并发安全：由 application 层单 goroutine（事件泵消费方）驱动。
// 归一规则：
//
//	IdLE --Load--> Loading --FileLoaded--> Playing ⇄ Paused
//	Loading --超时30s/EndFile(error)--> Error
//	Playing/Paused --EndFile(eof)--> Ended（application 决定队列下一步）
//	任意 --Stop--> Idle
//	Progress 事件透传（携带当前状态与位置，用于进度条/落库）
type Machine struct {
	state    State
	deadline time.Time // Loading 状态的超时截止点
}

// NewMachine 构造状态机，初始 Idle。
func NewMachine() *Machine { return &Machine{state: StateIdle} }

// State 返回当前状态。
func (m *Machine) State() State { return m.state }

// Load 进入 Loading（用户或队列发起加载）。now 为当前时刻，
// 超时截止点由此计算为 now+LoadingTimeout（30s，SPEC §5.3）。
func (m *Machine) Load(now time.Time) {
	m.state = StateLoading
	m.deadline = now.Add(LoadingTimeout)
}

// Stop 停止播放回到 Idle。
func (m *Machine) Stop() { m.state = StateIdle }

// Fail 直接进入 Error（application 检测到引擎崩溃等场景）。
func (m *Machine) Fail(err error) Event {
	m.state = StateError
	return Event{State: StateError, Err: err}
}

// Apply 消费一个引擎原始事件，返回归一事件与事件是否有效。
// 无效事件（状态机忽略，如 Idle 下的 Progress）返回 ok=false。
func (m *Machine) Apply(e RawEvent, now time.Time) (Event, bool) {
	// Loading 超时优先判定（无论当次事件类型）
	if m.state == StateLoading && now.After(m.deadline) {
		return m.fail(ErrLoadingTimeout), true
	}

	ev := Event{Position: e.Position, Duration: e.Duration}
	switch e.Type {
	case EventFileLoaded:
		if m.state != StateLoading && m.state != StatePlaying && m.state != StatePaused {
			return Event{}, false
		}
		m.state = StatePlaying
	case EventPaused:
		if m.state != StatePlaying {
			return Event{}, false
		}
		m.state = StatePaused
	case EventUnpaused:
		if m.state != StatePaused {
			return Event{}, false
		}
		m.state = StatePlaying
	case EventProgress:
		if m.state != StateLoading && m.state != StatePlaying && m.state != StatePaused {
			return Event{}, false
		}
		ev.State = m.state
		return ev, true
	case EventEndFile:
		switch e.EndReason {
		case EndReasonEOF:
			m.state = StateEnded
		case EndReasonStop:
			m.state = StateIdle
		default: // error 及未知原因
			return m.fail(e.Err), true
		}
	case EventEngineError:
		return m.fail(e.Err), true
	default:
		return Event{}, false
	}
	ev.State = m.state
	return ev, true
}

func (m *Machine) fail(err error) Event {
	m.state = StateError
	return Event{State: StateError, Err: err}
}

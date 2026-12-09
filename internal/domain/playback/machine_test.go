package playback

import (
	"errors"
	"testing"
	"time"
)

// now 返回固定基准时间点（超时测试用）。
func now() time.Time { return time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC) }

func TestHappyPath(t *testing.T) {
	m := NewMachine()
	if got := m.State(); got != StateIdle {
		t.Fatalf("initial state = %q, want idle", got)
	}

	m.Load(now())
	if got := m.State(); got != StateLoading {
		t.Fatalf("after Load = %q, want loading", got)
	}

	ev, ok := m.Apply(RawEvent{Type: EventFileLoaded}, now())
	if !ok || ev.State != StatePlaying {
		t.Fatalf("FileLoaded → (%q, %v), want playing", ev.State, ok)
	}

	ev, ok = m.Apply(RawEvent{Type: EventPaused}, now())
	if !ok || ev.State != StatePaused {
		t.Fatalf("Paused → (%q, %v), want paused", ev.State, ok)
	}

	ev, ok = m.Apply(RawEvent{Type: EventUnpaused}, now())
	if !ok || ev.State != StatePlaying {
		t.Fatalf("Unpaused → (%q, %v), want playing", ev.State, ok)
	}

	ev, ok = m.Apply(RawEvent{Type: EventEndFile, EndReason: EndReasonEOF}, now())
	if !ok || ev.State != StateEnded {
		t.Fatalf("EOF → (%q, %v), want ended", ev.State, ok)
	}
}

func TestLoadingTimeout(t *testing.T) {
	m := NewMachine()
	m.Load(now())

	// 30s 内的正常事件不超时
	if _, ok := m.Apply(RawEvent{Type: EventProgress}, now().Add(29*time.Second)); !ok {
		t.Fatal("progress at 29s should pass")
	}
	if m.State() != StateLoading {
		t.Fatalf("state = %q, want loading", m.State())
	}

	// 超过 30s → Error(ErrLoadingTimeout)
	ev, ok := m.Apply(RawEvent{Type: EventProgress}, now().Add(31*time.Second))
	if !ok || ev.State != StateError {
		t.Fatalf("timeout → (%q, %v), want error", ev.State, ok)
	}
	if !errors.Is(ev.Err, ErrLoadingTimeout) {
		t.Fatalf("err = %v, want ErrLoadingTimeout", ev.Err)
	}
}

func TestEndFileErrorTransitionsToError(t *testing.T) {
	m := NewMachine()
	m.Load(now())
	cause := errors.New("unsupported codec")

	ev, ok := m.Apply(RawEvent{Type: EventEndFile, EndReason: EndReasonError, Err: cause}, now())
	if !ok || ev.State != StateError {
		t.Fatalf("EndFile(error) → (%q, %v), want error", ev.State, ok)
	}
	if !errors.Is(ev.Err, cause) {
		t.Fatalf("err = %v, want wrapped cause", ev.Err)
	}
}

func TestEngineErrorTransitionsToError(t *testing.T) {
	m := NewMachine()
	m.Load(now())
	ev, _ := m.Apply(RawEvent{Type: EventFileLoaded}, now())
	_ = ev

	cause := errors.New("device lost")
	ev, ok := m.Apply(RawEvent{Type: EventEngineError, Err: cause}, now())
	if !ok || ev.State != StateError {
		t.Fatalf("engine error → (%q, %v), want error", ev.State, ok)
	}
	if !errors.Is(ev.Err, cause) {
		t.Fatalf("err = %v, want cause", ev.Err)
	}
}

func TestEndFileStopReturnsToIdle(t *testing.T) {
	m := NewMachine()
	m.Load(now())
	_, _ = m.Apply(RawEvent{Type: EventFileLoaded}, now())

	ev, ok := m.Apply(RawEvent{Type: EventEndFile, EndReason: EndReasonStop}, now())
	if !ok || ev.State != StateIdle {
		t.Fatalf("EndFile(stop) → (%q, %v), want idle", ev.State, ok)
	}
}

func TestStopFromPlaying(t *testing.T) {
	m := NewMachine()
	m.Load(now())
	_, _ = m.Apply(RawEvent{Type: EventFileLoaded}, now())

	m.Stop()
	if got := m.State(); got != StateIdle {
		t.Fatalf("after Stop = %q, want idle", got)
	}
	// Idle 下 progress 被忽略
	if _, ok := m.Apply(RawEvent{Type: EventProgress}, now()); ok {
		t.Fatal("progress in idle must be ignored")
	}
}

func TestProgressPassthrough(t *testing.T) {
	m := NewMachine()
	m.Load(now())
	_, _ = m.Apply(RawEvent{Type: EventFileLoaded}, now())

	ev, ok := m.Apply(RawEvent{Type: EventProgress, Position: 15 * time.Second, Duration: 100 * time.Second}, now())
	if !ok || ev.State != StatePlaying {
		t.Fatalf("progress → (%q, %v), want playing", ev.State, ok)
	}
	if ev.Position != 15*time.Second || ev.Duration != 100*time.Second {
		t.Fatalf("progress carries pos=%v dur=%v", ev.Position, ev.Duration)
	}
	if m.State() != StatePlaying {
		t.Fatalf("state after progress = %q, want playing", m.State())
	}
}

func TestIgnoredEvents(t *testing.T) {
	m := NewMachine()

	// Idle 下一切播放事件忽略
	if _, ok := m.Apply(RawEvent{Type: EventPaused}, now()); ok {
		t.Fatal("paused in idle must be ignored")
	}

	m.Load(now())
	// Loading 下 paused 事件忽略（还没开始播）
	if _, ok := m.Apply(RawEvent{Type: EventPaused}, now()); ok {
		t.Fatal("paused in loading must be ignored")
	}

	if _, ok := m.Apply(RawEvent{Type: EventType("unknown")}, now()); ok {
		t.Fatal("unknown event must be ignored")
	}
}

func TestEndedThenLoadNext(t *testing.T) {
	m := NewMachine()
	m.Load(now())
	_, _ = m.Apply(RawEvent{Type: EventFileLoaded}, now())
	_, _ = m.Apply(RawEvent{Type: EventEndFile, EndReason: EndReasonEOF}, now())

	// 队列决策后加载下一条
	m.Load(now().Add(time.Second))
	if got := m.State(); got != StateLoading {
		t.Fatalf("reload after ended = %q, want loading", got)
	}
	ev, ok := m.Apply(RawEvent{Type: EventFileLoaded}, now().Add(time.Second))
	if !ok || ev.State != StatePlaying {
		t.Fatalf("second FileLoaded → (%q, %v), want playing", ev.State, ok)
	}
}

func TestFailForcesErrorState(t *testing.T) {
	m := NewMachine()
	ev := m.Fail(errors.New("engine crashed"))
	if ev.State != StateError || m.State() != StateError {
		t.Fatalf("Fail → %q / %q, want error", ev.State, m.State())
	}
}

func TestEqualizerPresetValidate(t *testing.T) {
	ok := EqualizerPreset{Name: "pop", Bands: [10]float64{0, -1.5, 3, 0, 0, 0, -2, 0, 4, 12}}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid preset rejected: %v", err)
	}

	bad := EqualizerPreset{Name: "boom", Bands: [10]float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 12.5}}
	if err := bad.Validate(); err == nil {
		t.Fatal("+12.5dB must be rejected")
	}

	bad2 := EqualizerPreset{Name: "deep", Bands: [10]float64{-12.5, 0, 0, 0, 0, 0, 0, 0, 0, 0}}
	if err := bad2.Validate(); err == nil {
		t.Fatal("-12.5dB must be rejected")
	}
}

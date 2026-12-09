package service

import (
	"context"
	"testing"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
)

// tracksN 构造 n 个测试曲目。
func tracksN(n int) []playback.Track {
	out := make([]playback.Track, n)
	for i := range out {
		out[i] = playback.Track{
			Source: media.Source{URL: string(rune('a'+i)) + ".mp4", Kind: media.KindVideo},
			Title:  string(rune('A' + i)),
		}
	}
	return out
}

// waitFor 轮询条件直至成立（pump 为异步 goroutine）。
func waitFor(t *testing.T, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal(msg)
}

// eof 模拟自然播完。
func eof(eng *playback.FakeEngine) {
	eng.Emit(playback.RawEvent{Type: playback.EventEndFile, EndReason: playback.EndReasonEOF})
}

// fileLoaded 模拟媒体就绪。
func fileLoaded(eng *playback.FakeEngine) {
	eng.Emit(playback.RawEvent{Type: playback.EventFileLoaded})
}

func TestSequentialEndsAtTail(t *testing.T) {
	eng := playback.NewFakeEngine(64)
	svc := NewPlaybackService(eng)
	ctx := context.Background()

	if err := svc.PlayQueue(ctx, tracksN(3), 0); err != nil {
		t.Fatalf("play queue: %v", err)
	}
	got, _ := eng.LastSource()
	if got.URL != "a.mp4" {
		t.Fatalf("first source = %q, want a.mp4", got.URL)
	}

	eof(eng)
	waitFor(t, func() bool {
		s, _ := eng.LastSource()
		return s.URL == "b.mp4"
	}, "EOF 后应前进到 B")
	fileLoaded(eng)

	eof(eng)
	waitFor(t, func() bool {
		s, _ := eng.LastSource()
		return s.URL == "c.mp4"
	}, "EOF 后应前进到 C")
	fileLoaded(eng)

	eof(eng)
	waitFor(t, func() bool { return svc.State() == playback.StateIdle }, "顺序模式队尾应即停（Idle）")
}

func TestLoopOneReloadsSameTrack(t *testing.T) {
	eng := playback.NewFakeEngine(64)
	svc := NewPlaybackService(eng)
	ctx := context.Background()

	if err := svc.PlayQueue(ctx, tracksN(3), 0); err != nil {
		t.Fatalf("play queue: %v", err)
	}
	if err := svc.SetMode(ctx, playback.ModeLoopOne); err != nil {
		t.Fatalf("set mode: %v", err)
	}

	eof(eng)
	waitFor(t, func() bool { return svc.State() == playback.StateLoading }, "单曲循环应重载当前曲")
	fileLoaded(eng)

	got, _ := eng.LastSource()
	if got.URL != "a.mp4" {
		t.Fatalf("loop_one source = %q, want a.mp4（不换曲）", got.URL)
	}
}

func TestLoopAllCycles(t *testing.T) {
	eng := playback.NewFakeEngine(64)
	svc := NewPlaybackService(eng)
	ctx := context.Background()

	if err := svc.PlayQueue(ctx, tracksN(3), 0); err != nil {
		t.Fatalf("play queue: %v", err)
	}
	if err := svc.SetMode(ctx, playback.ModeLoopAll); err != nil {
		t.Fatalf("set mode: %v", err)
	}

	want := []string{"b.mp4", "c.mp4", "a.mp4"}
	for _, w := range want {
		eof(eng)
		url := w
		waitFor(t, func() bool {
			s, _ := eng.LastSource()
			return s.URL == url
		}, "列表循环应轮转 "+url)
		fileLoaded(eng)
	}
}

func TestShuffleNoImmediateRepeatAndFullCoverage(t *testing.T) {
	eng := playback.NewFakeEngine(64)
	svc := NewPlaybackService(eng)
	ctx := context.Background()
	tracks := tracksN(5)

	if err := svc.PlayQueue(ctx, tracks, 0); err != nil {
		t.Fatalf("play queue: %v", err)
	}
	if err := svc.SetMode(ctx, playback.ModeShuffle); err != nil {
		t.Fatalf("set mode: %v", err)
	}

	seen := map[string]bool{"a.mp4": true} // 首曲 A 已播
	prev := "a.mp4"
	for len(seen) < len(tracks) {
		eof(eng)
		var cur string
		waitFor(t, func() bool {
			s, _ := eng.LastSource()
			cur = s.URL
			return seen[cur] == false
		}, "随机模式应播放未播曲目")
		seen[cur] = true
		if cur == prev {
			t.Fatalf("连续重复：%q", cur)
		}
		fileLoaded(eng)
		prev = cur
	}
	if len(seen) != 5 {
		t.Fatalf("coverage = %d, want 5", len(seen))
	}

	// 队尾即停
	eof(eng)
	waitFor(t, func() bool { return svc.State() == playback.StateIdle }, "随机模式队尾应即停")
}

func TestNextPrevBounds(t *testing.T) {
	eng := playback.NewFakeEngine(64)
	svc := NewPlaybackService(eng)
	ctx := context.Background()
	if err := svc.PlayQueue(ctx, tracksN(3), 0); err != nil {
		t.Fatalf("play queue: %v", err)
	}
	fileLoaded(eng)

	_ = svc.Next(ctx)
	waitFor(t, func() bool {
		s, _ := eng.LastSource()
		return s.URL == "b.mp4"
	}, "Next 应到 B")
	fileLoaded(eng)

	_ = svc.Next(ctx)
	waitFor(t, func() bool {
		s, _ := eng.LastSource()
		return s.URL == "c.mp4"
	}, "Next 应到 C")
	fileLoaded(eng)

	_ = svc.Next(ctx) // 队尾：无动作
	got, _ := eng.LastSource()
	if got.URL != "c.mp4" {
		t.Fatalf("tail Next changed source to %q, want c.mp4", got.URL)
	}

	_ = svc.Prev(ctx)
	waitFor(t, func() bool {
		s, _ := eng.LastSource()
		return s.URL == "b.mp4"
	}, "Prev 应回 B")

	// loop_all 下 Prev 从队首绕到末尾
	if err := svc.SetMode(ctx, playback.ModeLoopAll); err != nil {
		t.Fatalf("set mode: %v", err)
	}
	_ = svc.PlayQueue(ctx, tracksN(3), 0)
	fileLoaded(eng)
	_ = svc.Prev(ctx)
	waitFor(t, func() bool {
		s, _ := eng.LastSource()
		return s.URL == "c.mp4"
	}, "loop_all 下队首 Prev 应绕到 C")
}

func TestQueueValidation(t *testing.T) {
	eng := playback.NewFakeEngine(64)
	svc := NewPlaybackService(eng)
	ctx := context.Background()

	if err := svc.PlayQueue(ctx, nil, 0); err == nil {
		t.Fatal("空队列必须报错")
	}
	if err := svc.PlayQueue(ctx, tracksN(3), 3); err == nil {
		t.Fatal("start 越界必须报错")
	}
	if err := svc.SetMode(ctx, "chaos"); err == nil {
		t.Fatal("非法模式必须报错")
	}
}

func TestSubscribeReceivesStateEvents(t *testing.T) {
	eng := playback.NewFakeEngine(64)
	svc := NewPlaybackService(eng)
	events := svc.Subscribe()
	ctx := context.Background()

	if err := svc.PlayQueue(ctx, tracksN(1), 0); err != nil {
		t.Fatalf("play queue: %v", err)
	}

	// Loading 事件应送达订阅者
	deadline := time.Now().Add(2 * time.Second)
	got := false
	for time.Now().Before(deadline) {
		select {
		case ev := <-events:
			if ev.State == playback.StateLoading {
				got = true
			}
		default:
		}
		if got {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !got {
		t.Fatal("订阅者未收到 Loading 事件")
	}
}

func TestCommandPassthrough(t *testing.T) {
	eng := playback.NewFakeEngine(64)
	svc := NewPlaybackService(eng)
	ctx := context.Background()

	if err := svc.SetVolume(ctx, 50); err != nil {
		t.Fatalf("volume: %v", err)
	}
	if got := eng.Volume(); got != 50 {
		t.Fatalf("volume = %d, want 50", got)
	}
	if err := svc.SetVolume(ctx, 150); err == nil {
		t.Fatal("volume 150 必须报错")
	}
	if err := svc.SetSpeed(ctx, 2.0); err != nil {
		t.Fatalf("speed: %v", err)
	}
	if err := svc.Seek(ctx, -1*time.Second); err == nil {
		t.Fatal("负 seek 必须报错")
	}
}

func TestPlayTrackSingle(t *testing.T) {
	eng := playback.NewFakeEngine(64)
	svc := NewPlaybackService(eng)
	ctx := context.Background()

	if err := svc.PlayTrack(ctx, playback.Track{
		Source: media.Source{URL: "x.mp3", Kind: media.KindAudio}, Title: "X",
	}); err != nil {
		t.Fatalf("play track: %v", err)
	}
	waitFor(t, func() bool {
		s, _ := eng.LastSource()
		return s.URL == "x.mp3"
	}, "PlayTrack 应加载单曲")
	cur, ok := svc.Current()
	if !ok || cur.Title != "X" {
		t.Fatalf("current = %+v (%v), want X", cur, ok)
	}
}

func TestSetModeSameIsNoop(t *testing.T) {
	eng := playback.NewFakeEngine(64)
	svc := NewPlaybackService(eng)
	if err := svc.SetMode(context.Background(), playback.ModeSequential); err != nil {
		t.Fatalf("set same mode: %v", err)
	}
	if svc.Mode() != playback.ModeSequential {
		t.Fatalf("mode = %q", svc.Mode())
	}
}

func TestStopPublishesIdle(t *testing.T) {
	eng := playback.NewFakeEngine(64)
	svc := NewPlaybackService(eng)
	events := svc.Subscribe()
	ctx := context.Background()

	_ = svc.PlayQueue(ctx, tracksN(1), 0)
	_ = svc.Stop(ctx)

	waitFor(t, func() bool { return svc.State() == playback.StateIdle }, "Stop 后应 Idle")
	deadline := time.Now().Add(2 * time.Second)
	got := false
	for time.Now().Before(deadline) {
		select {
		case ev := <-events:
			if ev.State == playback.StateIdle {
				got = true
			}
		default:
		}
		if got {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !got {
		t.Fatal("订阅者未收到 Idle 事件")
	}
}

func TestLoadInvalidSourceFails(t *testing.T) {
	eng := playback.NewFakeEngine(64)
	svc := NewPlaybackService(eng)
	ctx := context.Background()

	bad := []playback.Track{{Source: media.Source{URL: "", Kind: media.KindVideo}, Title: "bad"}}
	if err := svc.PlayQueue(ctx, bad, 0); err == nil {
		t.Fatal("非法源的曲目加载必须报错")
	}
}

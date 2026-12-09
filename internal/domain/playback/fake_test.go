package playback

import (
	"context"
	"testing"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
)

func TestFakeVolumeBounds(t *testing.T) {
	f := NewFakeEngine(8)
	if err := f.SetVolume(-1); err == nil {
		t.Fatal("volume -1 must fail")
	}
	if err := f.SetVolume(101); err == nil {
		t.Fatal("volume 101 must fail")
	}
	if err := f.SetVolume(0); err != nil {
		t.Fatalf("volume 0: %v", err)
	}
	if err := f.SetVolume(100); err != nil {
		t.Fatalf("volume 100: %v", err)
	}
	if got := f.Volume(); got != 100 {
		t.Fatalf("volume = %d, want 100", got)
	}
}

func TestFakeLoadRecordsSource(t *testing.T) {
	f := NewFakeEngine(8)
	ctx := context.Background()

	if err := f.Load(ctx, media.Source{URL: "", Kind: media.KindVideo}, 0); err == nil {
		t.Fatal("empty URL must fail")
	}

	src := media.Source{URL: `D:\Movies\a.mp4`, Kind: media.KindVideo}
	start := 30 * time.Second
	if err := f.Load(ctx, src, start); err != nil {
		t.Fatalf("load: %v", err)
	}
	got, ok := f.LastSource()
	if !ok || got.URL != src.URL || got.Kind != src.Kind {
		t.Fatalf("last source = %+v (%v)", got, ok)
	}
	if f.startAt != start {
		t.Fatalf("startAt = %v, want %v", f.startAt, start)
	}
}

func TestFakeLoadAfterClose(t *testing.T) {
	f := NewFakeEngine(8)
	_ = f.Close()
	err := f.Load(context.Background(), media.Source{URL: "x", Kind: media.KindAudio}, 0)
	if err == nil {
		t.Fatal("load after close must fail")
	}
}

func TestFakeEqualizer(t *testing.T) {
	f := NewFakeEngine(8)
	bad := EqualizerPreset{Name: "bad", Bands: [10]float64{13, 0, 0, 0, 0, 0, 0, 0, 0, 0}}
	if err := f.SetEqualizer(bad); err == nil {
		t.Fatal("out-of-range preset must fail")
	}
	good := EqualizerPreset{Name: "pop", Bands: [10]float64{0, 0, 2, 0, 0, 0, 0, 0, 0, -1}}
	if err := f.SetEqualizer(good); err != nil {
		t.Fatalf("set eq: %v", err)
	}
	if err := f.ClearEqualizer(); err != nil {
		t.Fatalf("clear eq: %v", err)
	}
}

func TestFakeSubtitleLifecycle(t *testing.T) {
	f := NewFakeEngine(8)
	ctx := context.Background()
	_ = f.AddSubtitle(ctx, "a.srt", true)
	_ = f.AddSubtitle(ctx, "b.ass", false)
	if got := f.SubtitleCount(); got != 2 {
		t.Fatalf("subs = %d, want 2", got)
	}
	_ = f.ClearSubtitles()
	if got := f.SubtitleCount(); got != 0 {
		t.Fatalf("subs after clear = %d, want 0", got)
	}
}

func TestFakeEmitNonBlocking(t *testing.T) {
	f := NewFakeEngine(2)
	f.Emit(RawEvent{Type: EventFileLoaded})
	f.Emit(RawEvent{Type: EventProgress})
	f.Emit(RawEvent{Type: EventProgress}) // 缓冲满，丢弃不阻塞
	if len(f.Events()) != 2 {
		t.Fatalf("buffered events = %d, want 2", len(f.Events()))
	}
}

func TestFakeAttachCount(t *testing.T) {
	f := NewFakeEngine(8)
	ctx := context.Background()
	_ = f.Attach(ctx, NoSurface{})
	_ = f.Attach(ctx, NoSurface{})
	if got := f.AttachCount(); got != 2 {
		t.Fatalf("attach count = %d, want 2（迷你模式重新绑定场景）", got)
	}
	if got := f.Capabilities(); !got.Equalizer {
		t.Fatal("fake engine should claim equalizer capability")
	}
}

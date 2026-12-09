package playback

import (
	"testing"
	"time"
)

func TestFakePlaybackCommands(t *testing.T) {
	f := NewFakeEngine(8)

	// 无副作用命令全部可达
	if err := f.Play(); err != nil {
		t.Fatalf("play: %v", err)
	}
	if err := f.Pause(); err != nil {
		t.Fatalf("pause: %v", err)
	}
	if err := f.Toggle(); err != nil {
		t.Fatalf("toggle: %v", err)
	}
	if err := f.Stop(); err != nil {
		t.Fatalf("stop: %v", err)
	}

	if err := f.Seek(-1 * time.Second); err == nil {
		t.Fatal("negative seek must fail")
	}
	if err := f.Seek(5 * time.Second); err != nil {
		t.Fatalf("seek: %v", err)
	}
	if pos, err := f.Position(); err != nil || pos != 5*time.Second {
		t.Fatalf("position = %v (%v), want 5s", pos, err)
	}
	if _, err := f.Duration(); err != nil {
		t.Fatalf("duration: %v", err)
	}

	if err := f.SetMute(true); err != nil {
		t.Fatalf("mute: %v", err)
	}
	if err := f.SetSpeed(-1); err == nil {
		t.Fatal("non-positive speed must fail")
	}
	if err := f.SetSpeed(2.0); err != nil {
		t.Fatalf("speed 2.0: %v", err)
	}
}

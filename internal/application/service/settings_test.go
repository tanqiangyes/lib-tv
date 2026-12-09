package service

import (
	"context"
	"testing"

	"github.com/tanqiangyes/lib-tv/internal/domain/settings"
)

// fakeRepo 是 settings.Repository 的内存实现（服务层单测用）。
type fakeRepo struct {
	data map[string]string
}

func newFakeRepo() *fakeRepo { return &fakeRepo{data: map[string]string{}} }

func (f *fakeRepo) All(ctx context.Context) (map[string]string, error) {
	out := make(map[string]string, len(f.data))
	for k, v := range f.data {
		out[k] = v
	}
	return out, nil
}

func (f *fakeRepo) Put(ctx context.Context, key, value string) error {
	f.data[key] = value
	return nil
}

func TestDefaultsOnEmptyRepo(t *testing.T) {
	svc, err := NewSettingsService(context.Background(), newFakeRepo())
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	snap := svc.Snapshot()
	want := settings.Default()
	if snap != want {
		t.Fatalf("snapshot = %+v, want defaults %+v", snap, want)
	}
}

func TestSetThemePersistedAndReloaded(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	svc, err := NewSettingsService(ctx, repo)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	if err := svc.SetTheme(ctx, "dark"); err != nil {
		t.Fatalf("set theme: %v", err)
	}
	if got := svc.Snapshot().Theme; got != "dark" {
		t.Fatalf("snapshot theme = %q, want dark", got)
	}

	// 新服务实例从仓储读到持久化值
	svc2, err := NewSettingsService(ctx, repo)
	if err != nil {
		t.Fatalf("new service 2: %v", err)
	}
	if got := svc2.Snapshot().Theme; got != "dark" {
		t.Fatalf("reloaded theme = %q, want dark", got)
	}

	// 非法值报错且快照不变
	if err := svc.SetTheme(ctx, "neon"); err == nil {
		t.Fatal("invalid theme must fail")
	}
	if got := svc.Snapshot().Theme; got != "dark" {
		t.Fatalf("snapshot theme after invalid = %q, want dark（不被污染）", got)
	}
}

func TestSetDefaultSpeedValidation(t *testing.T) {
	ctx := context.Background()
	svc, err := NewSettingsService(ctx, newFakeRepo())
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	if err := svc.SetDefaultSpeed(ctx, 0.9); err == nil {
		t.Fatal("0.9 不在档位表，必须报错")
	}
	if err := svc.SetDefaultSpeed(ctx, 1.5); err != nil {
		t.Fatalf("1.5 合法档位: %v", err)
	}
	if got := svc.Snapshot().DefaultSpeed; got != 1.5 {
		t.Fatalf("speed = %v, want 1.5", got)
	}
}

func TestSubtitleStyleRoundtrip(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	svc, err := NewSettingsService(ctx, repo)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	st := settings.SubtitleStyle{Size: 40, Color: "#FFCC00", Border: 3, Offset: 10}
	if err := svc.SetSubtitleStyle(ctx, st); err != nil {
		t.Fatalf("set subtitle style: %v", err)
	}

	svc2, err := NewSettingsService(ctx, repo)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got := svc2.Snapshot().SubtitleStyle; got != st {
		t.Fatalf("subtitle style = %+v, want %+v", got, st)
	}
}

func TestResumeAndPlayModeAndPreset(t *testing.T) {
	ctx := context.Background()
	svc, err := NewSettingsService(ctx, newFakeRepo())
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	if err := svc.SetResumeEnabled(ctx, false); err != nil {
		t.Fatalf("set resume: %v", err)
	}
	if svc.Snapshot().ResumeEnabled {
		t.Fatal("resume should be false")
	}

	if err := svc.SetPlayMode(ctx, "shuffle"); err != nil {
		t.Fatalf("set mode: %v", err)
	}
	if err := svc.SetPlayMode(ctx, "chaos"); err == nil {
		t.Fatal("非法播放模式必须报错")
	}

	if err := svc.SetEqualizerPreset(ctx, "vocal"); err != nil {
		t.Fatalf("set preset: %v", err)
	}
	if err := svc.SetEqualizerPreset(ctx, "megabass"); err == nil {
		t.Fatal("非法预设必须报错")
	}

	if err := svc.SetLanguage(ctx, "ja"); err != nil {
		t.Fatalf("set language: %v", err)
	}
	if err := svc.SetLanguage(ctx, "fr"); err == nil {
		t.Fatal("非法语言必须报错")
	}
}

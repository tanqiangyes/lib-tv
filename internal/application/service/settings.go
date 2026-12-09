// Package service 装载应用服务层：用例编排与领域端口调用。
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/tanqiangyes/lib-tv/internal/domain/settings"
)

// SettingsService 设置服务：类型化快照（内存）+ 变更即写库（FR-28）。
type SettingsService struct {
	repo settings.Repository

	mu   sync.RWMutex
	snap settings.Settings
}

// NewSettingsService 构造服务并从仓储加载快照（缺省键使用默认值）。
func NewSettingsService(ctx context.Context, repo settings.Repository) (*SettingsService, error) {
	s := &SettingsService{repo: repo}
	if err := s.reload(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

// Snapshot 返回当前设置快照（只读使用）。
func (s *SettingsService) Snapshot() settings.Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snap
}

// SetTheme 设置主题（follow|light|dark），非法值报错。
func (s *SettingsService) SetTheme(ctx context.Context, v string) error {
	if !settings.ValidTheme(v) {
		return fmt.Errorf("invalid theme %q: want one of %v", v, settings.Themes)
	}
	return s.setString(ctx, settings.KeyTheme, v, func(x *settings.Settings) { x.Theme = v })
}

// SetLanguage 设置界面语言（follow|zh-Hans|en|ja|ko），非法值报错。
func (s *SettingsService) SetLanguage(ctx context.Context, v string) error {
	if !settings.ValidLanguage(v) {
		return fmt.Errorf("invalid language %q: want one of %v", v, settings.Languages)
	}
	return s.setString(ctx, settings.KeyLanguage, v, func(x *settings.Settings) { x.Language = v })
}

// SetDefaultSpeed 设置默认倍速（须为合法档位），非法值报错。
func (s *SettingsService) SetDefaultSpeed(ctx context.Context, v float64) error {
	if !settings.ValidSpeed(v) {
		return fmt.Errorf("invalid speed %v: want one of %v", v, settings.Speeds)
	}
	return s.set(ctx, settings.KeyDefaultSpeed, fmt.Sprintf("%v", v), func(x *settings.Settings) { x.DefaultSpeed = v })
}

// SetPlayMode 设置播放模式（FR-11 四种），非法值报错。
func (s *SettingsService) SetPlayMode(ctx context.Context, v string) error {
	if !settings.ValidPlayMode(v) {
		return fmt.Errorf("invalid play mode %q: want one of %v", v, settings.PlayModes)
	}
	return s.setString(ctx, settings.KeyPlayMode, v, func(x *settings.Settings) { x.PlayMode = v })
}

// SetResumeEnabled 开关"继续播放"提示（FR-20）。
func (s *SettingsService) SetResumeEnabled(ctx context.Context, v bool) error {
	return s.set(ctx, settings.KeyResume, fmt.Sprintf("%t", v), func(x *settings.Settings) { x.ResumeEnabled = v })
}

// SetEqualizerPreset 设置均衡器预设（FR-17），非法值报错。
func (s *SettingsService) SetEqualizerPreset(ctx context.Context, v string) error {
	if !settings.ValidPreset(v) {
		return fmt.Errorf("invalid equalizer preset %q: want one of %v", v, settings.Presets)
	}
	return s.setString(ctx, settings.KeyEqualizerPreset, v, func(x *settings.Settings) { x.EqualizerPreset = v })
}

// SetSubtitleStyle 设置字幕样式（JSON 序列化存储，FR-15）。
func (s *SettingsService) SetSubtitleStyle(ctx context.Context, st settings.SubtitleStyle) error {
	raw, err := json.Marshal(st)
	if err != nil {
		return fmt.Errorf("marshal subtitle style: %w", err)
	}
	return s.set(ctx, settings.KeySubtitleStyle, string(raw), func(x *settings.Settings) { x.SubtitleStyle = st })
}

// set 内部通用写入：持久化成功后更新快照。
func (s *SettingsService) set(ctx context.Context, key, value string, apply func(*settings.Settings)) error {
	if err := s.repo.Put(ctx, key, value); err != nil {
		return fmt.Errorf("persist setting %q: %w", key, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	apply(&s.snap)
	return nil
}

func (s *SettingsService) setString(ctx context.Context, key, value string, apply func(*settings.Settings)) error {
	return s.set(ctx, key, value, apply)
}

// reload 从仓储读取全部键值并叠加到默认值上。
func (s *SettingsService) reload(ctx context.Context) error {
	stored, err := s.repo.All(ctx)
	if err != nil {
		return fmt.Errorf("load settings: %w", err)
	}
	snap := settings.Default()
	if v, ok := stored[settings.KeyTheme]; ok {
		snap.Theme = v
	}
	if v, ok := stored[settings.KeyLanguage]; ok {
		snap.Language = v
	}
	if v, ok := stored[settings.KeyDefaultSpeed]; ok {
		snap.DefaultSpeed = parseStoredFloat(v, snap.DefaultSpeed)
	}
	if v, ok := stored[settings.KeyPlayMode]; ok {
		snap.PlayMode = v
	}
	if v, ok := stored[settings.KeyResume]; ok {
		snap.ResumeEnabled = v == "true"
	}
	if v, ok := stored[settings.KeySubtitleStyle]; ok {
		var st settings.SubtitleStyle
		if json.Unmarshal([]byte(v), &st) == nil {
			snap.SubtitleStyle = st
		}
	}
	if v, ok := stored[settings.KeyEqualizerPreset]; ok {
		snap.EqualizerPreset = v
	}
	if v, ok := stored[settings.KeyHotkeys]; ok {
		snap.HotkeysJSON = v
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snap = snap
	return nil
}

func parseStoredFloat(v string, fallback float64) float64 {
	var f float64
	if _, err := fmt.Sscanf(v, "%g", &f); err != nil {
		return fallback
	}
	return f
}

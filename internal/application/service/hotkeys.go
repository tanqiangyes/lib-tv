package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/tanqiangyes/lib-tv/internal/domain/settings"
)

// HotkeysService 全局快捷键服务（FR-29）。
type HotkeysService struct {
	mu       sync.RWMutex
	bindings map[string]string // action -> key combo (如 "Ctrl+Alt+P")
	settings *serviceSettings
}

// serviceSettings 避免与 settings 包名冲突的别名。
type serviceSettings = SettingsService

// HotkeyAction 快捷键动作。
type HotkeyAction string

const (
	ActionPlayPause HotkeyAction = "play_pause"
	ActionVolUp     HotkeyAction = "volume_up"
	ActionVolDown   HotkeyAction = "volume_down"
	ActionNext      HotkeyAction = "next"
	ActionPrev      HotkeyAction = "prev"
	ActionMiniMode  HotkeyAction = "mini_mode"
)

// DefaultHotkeys 默认快捷键绑定。
var DefaultHotkeys = map[HotkeyAction]string{
	ActionPlayPause: "Ctrl+Alt+P",
	ActionVolUp:     "Ctrl+Alt+Up",
	ActionVolDown:   "Ctrl+Alt+Down",
	ActionNext:      "Ctrl+Alt+Right",
	ActionPrev:      "Ctrl+Alt+Left",
	ActionMiniMode:  "Ctrl+Alt+M",
}

// NewHotkeysService 创建快捷键服务。
func NewHotkeysService(settingsSvc *SettingsService) *HotkeysService {
	s := &HotkeysService{settings: settingsSvc}
	// 从设置加载
	snap := settingsSvc.Snapshot()
	if snap.HotkeysJSON != "" {
		// TODO: 解析 JSON 恢复绑定
	}
	// 默认绑定
	s.bindings = make(map[string]string)
	for action, key := range DefaultHotkeys {
		s.bindings[string(action)] = key
	}
	return s
}

// Bind 绑定快捷键（保存时全表查重，冲突返回 E-HOTKEY-010）。
func (s *HotkeysService) Bind(ctx context.Context, action HotkeyAction, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 全表查重：key 是否已被其他动作绑定
	for a, k := range s.bindings {
		if k == key && HotkeyAction(a) != action {
			return &ConflictError{Key: key, Action: a}
		}
	}

	s.bindings[string(action)] = key

	// 持久化到设置
	if s.settings != nil {
		_ = s.settings.SetHotkeysJSON(ctx, s.serialize())
	}
	return nil
}

// Get 获取动作的快捷键绑定。
func (s *HotkeysService) Get(action HotkeyAction) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.bindings[string(action)]
}

// All 返回全部绑定。
func (s *HotkeysService) All() map[HotkeyAction]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[HotkeyAction]string, len(s.bindings))
	for a, k := range s.bindings {
		out[HotkeyAction(a)] = k
	}
	return out
}

// serialize 序列化绑定为 JSON（简化）。
func (s *HotkeysService) serialize() string {
	result := "{"
	first := true
	for a, k := range s.bindings {
		if !first {
			result += ","
		}
		result += fmt.Sprintf("%q:%q", a, k)
		first = false
	}
	result += "}"
	return result
}

// serializeSafe 供 SetHotkeysJSON 调用。
func (s *HotkeysService) serializeSafe() string { return s.serialize() }

// ConflictError 快捷键冲突错误（E-HOTKEY-010）。
type ConflictError struct {
	Key    string
	Action string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("hotkey %q conflicts with action %q", e.Key, e.Action)
}

// serializeForSettings JSON 序列化（供 SetHotkeysJSON）。
func (s *HotkeysService) serializeForSettings() string { return s.serializeSafe() }

// SetHotkeysJSON 持久化（调用 settings 服务）。
func (s *SettingsService) SetHotkeysJSON(ctx context.Context, json string) error {
	return s.set(ctx, settings.KeyHotkeys, json, func(x *settings.Settings) { x.HotkeysJSON = json })
}

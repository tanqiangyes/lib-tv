package service

import (
	"fmt"
	"sync"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/plugin"
)

// PluginManager 插件管理器（FR-22/23）。
type PluginManager struct {
	mu       sync.RWMutex
	plugins  []pluginEntry
	canceled map[string]bool // 禁用的插件 ID
}

// pluginEntry 插件条目。
type pluginEntry struct {
	plugin  plugin.Plugin
	enabled bool
}

// NewPluginManager 创建插件管理器。
func NewPluginManager() *PluginManager {
	return &PluginManager{
		canceled: make(map[string]bool),
	}
}

// Register 注册插件（组合根显式注册，D8）。
func (m *PluginManager) Register(p plugin.Plugin) error {
	desc := p.Descriptor()
	if desc.ID == "" {
		return fmt.Errorf("plugin ID is required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	for _, entry := range m.plugins {
		if entry.plugin.Descriptor().ID == desc.ID {
			return fmt.Errorf("plugin %q already registered", desc.ID)
		}
	}
	m.plugins = append(m.plugins, pluginEntry{plugin: p, enabled: true})
	return nil
}

// List 列出全部插件描述符。
func (m *PluginManager) List() []plugin.Descriptor {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]plugin.Descriptor, 0, len(m.plugins))
	for _, entry := range m.plugins {
		out = append(out, entry.plugin.Descriptor())
	}
	return out
}

// SetEnabled 启用/禁用插件（即时生效，FR-23）。
func (m *PluginManager) SetEnabled(id string, enabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, entry := range m.plugins {
		if entry.plugin.Descriptor().ID == id {
			m.plugins[i].enabled = enabled
			return nil
		}
	}
	return fmt.Errorf("plugin %q not found", id)
}

// IsEnabled 检查插件是否启用。
func (m *PluginManager) IsEnabled(id string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, entry := range m.plugins {
		if entry.plugin.Descriptor().ID == id {
			return entry.enabled
		}
	}
	return false
}

// ByKind 查询指定能力的启用插件。
func (m *PluginManager) ByKind(kind plugin.Kind) []plugin.Plugin {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []plugin.Plugin{}
	for _, entry := range m.plugins {
		if !entry.enabled {
			continue
		}
		for _, k := range entry.plugin.Descriptor().Kinds {
			if k == kind {
				out = append(out, entry.plugin)
				break
			}
		}
	}
	return out
}

// callTimeout 插件方法调用超时时间（10s，SPEC §5.4）。
const callTimeout = 10 * time.Second

// CallSafe 安全调用插件方法（10s 超时 + recover panic 隔离）。
func CallSafe(fn func() (err error)) (err error) {
	done := make(chan error, 1)

	go func() {
		// recover 必须在被调用的 goroutine 中执行
		defer func() {
			if r := recover(); r != nil {
				done <- fmt.Errorf("plugin panic: %v", r)
			}
		}()
		done <- fn()
	}()

	select {
	case err = <-done:
		return err
	case <-time.After(callTimeout):
		return fmt.Errorf("plugin call timeout (%v)", callTimeout)
	}
}

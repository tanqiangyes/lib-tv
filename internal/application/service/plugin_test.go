package service

import (
	"context"
	"testing"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/plugin"
)

// fakePlugin 测试用插件。
type fakePlugin struct {
	desc        plugin.Descriptor
	panicOnCall bool
	slowOnCall  bool
	enabled     bool
}

func (f *fakePlugin) Descriptor() plugin.Descriptor { return f.desc }
func (f *fakePlugin) OnEnable(ctx context.Context) error {
	if f.panicOnCall {
		panic("panic on enable")
	}
	if f.slowOnCall {
		time.Sleep(11 * time.Second)
	}
	f.enabled = true
	return nil
}
func (f *fakePlugin) OnDisable(ctx context.Context) error {
	f.enabled = false
	return nil
}

// slowPlugin 慢速插件（超时测试用）。
type slowPlugin struct{}

func (s *slowPlugin) Descriptor() plugin.Descriptor {
	return plugin.Descriptor{ID: "slow", Name: "Slow", Version: "1.0", Author: "test", Kinds: []plugin.Kind{plugin.KindLyrics}}
}
func (s *slowPlugin) OnEnable(ctx context.Context) error {
	time.Sleep(11 * time.Second) // 超过 10s 超时
	return nil
}
func (s *slowPlugin) OnDisable(ctx context.Context) error { return nil }

func TestPluginManager(t *testing.T) {
	m := NewPluginManager()

	// 注册插件
	p1 := &fakePlugin{desc: plugin.Descriptor{
		ID: "test1", Name: "Test1", Version: "1.0", Author: "test",
		Kinds: []plugin.Kind{plugin.KindContentSource},
	}}
	if err := m.Register(p1); err != nil {
		t.Fatalf("register: %v", err)
	}

	// 重复注册报错
	if err := m.Register(p1); err == nil {
		t.Fatal("duplicate register must fail")
	}

	// 空插件 ID 报错
	if err := m.Register(&fakePlugin{}); err == nil {
		t.Fatal("empty ID register must fail")
	}

	// 列表
	list := m.List()
	if len(list) != 1 || list[0].ID != "test1" {
		t.Fatalf("list = %+v", list)
	}

	// ByKind
	contentPlugins := m.ByKind(plugin.KindContentSource)
	if len(contentPlugins) != 1 {
		t.Fatalf("ByKind content = %d, want 1", len(contentPlugins))
	}
	lyricsPlugins := m.ByKind(plugin.KindLyrics)
	if len(lyricsPlugins) != 0 {
		t.Fatalf("ByKind lyrics = %d, want 0", len(lyricsPlugins))
	}

	// 禁用后 ByKind 不返回
	if err := m.SetEnabled("test1", false); err != nil {
		t.Fatalf("disable: %v", err)
	}
	contentPlugins = m.ByKind(plugin.KindContentSource)
	if len(contentPlugins) != 0 {
		t.Fatalf("ByKind after disable = %d, want 0", len(contentPlugins))
	}

	// 重新启用
	if err := m.SetEnabled("test1", true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if !m.IsEnabled("test1") {
		t.Fatal("plugin should be enabled")
	}

	// 未注册的插件禁用报错
	if err := m.SetEnabled("notexist", false); err == nil {
		t.Fatal("disable notexist must fail")
	}
}

func TestPluginManagerPanicIsolation(t *testing.T) {
	m := NewPluginManager()

	// 注册 panic 插件
	p1 := &fakePlugin{desc: plugin.Descriptor{
		ID: "panic1", Name: "Panic1", Version: "1.0", Author: "test",
		Kinds: []plugin.Kind{plugin.KindMetadata},
	}, panicOnCall: true}
	if err := m.Register(p1); err != nil {
		t.Fatalf("register: %v", err)
	}

	// panic 被隔离（CallSafe 恢复），主程序存活
	err := CallSafe(func() error { panic("boom") })
	if err == nil {
		t.Fatal("CallSafe must catch panic")
	}

	// 插件管理器仍可用
	list := m.List()
	if len(list) != 1 {
		t.Fatalf("list = %d, want 1", len(list))
	}
}

func TestCallSafeTimeout(t *testing.T) {
	// 超时测试：Sleep 11s，CallSafe 10s 超时
	err := CallSafe(func() error {
		time.Sleep(11 * time.Second)
		return nil
	})
	if err == nil {
		t.Fatal("CallSafe must timeout")
	}
}

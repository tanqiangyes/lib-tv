# LibTV 插件接口文档

## 概述

LibTV 通过接口化插件架构扩展内容源与元数据能力。插件在**组合根**（`cmd/libtv/main.go`）显式注册，调用统一 10s 超时 + `recover()` panic 隔离（SPEC §5.4）。

## 三类扩展接口

| 接口 | 能力类型 | 方法 |
|------|----------|------|
| `ContentSource` | `content_source` | `Search(q, page)` + `Resolve(itemID)` |
| `MetadataProvider` | `metadata` | `Enrich(m)` |
| `LyricsProvider` | `lyrics` | `Find(trackQuery)` |

所有插件必须实现基础接口 `Plugin`（`Descriptor()` + `OnEnable()` + `OnDisable()`）。

## 接口签名

```go
// domain/plugin/plugin.go

type Plugin interface {
    Descriptor() Descriptor
    OnEnable(ctx context.Context) error
    OnDisable(ctx context.Context) error
}

type ContentSource interface {
    Plugin
    Search(ctx context.Context, q string, page int) ([]ContentItem, error)
    Resolve(ctx context.Context, itemID string) (Source, error)
}

type MetadataProvider interface {
    Plugin
    Enrich(ctx context.Context, m *Metadata) error
}

type LyricsProvider interface {
    Plugin
    Find(ctx context.Context, track TrackQuery) (*LyricsData, error)
}
```

## 生命周期

1. **注册**：组合根 `PluginManager.Register(p)` 显式注册。
2. **启用**：`OnEnable(ctx)` 被调用（默认启用）。
3. **禁用**：UI 插件页 `Switch` → `PluginManager.SetEnabled(id, false)` → `OnDisable(ctx)` → 能力入口即时消失。
4. **调用**：UI 触发能力查询 → `ByKind(kind)` → `CallSafe(fn)`（10s 超时 + panic 隔离）。

## 接入步骤（新插件 ≤ 200 行）

1. 创建插件包（如 `internal/infrastructure/plugins/myplugin/`）。
2. 实现 `Plugin` + 扩展接口。
3. 在组合根注册：`pluginManager.Register(myplugin.New())`。
4. （可选）UI 插件页自动展示（通过 `PluginManager.List()`）。

### 示例：最小内容源插件

```go
package myplugin

import "context"
import "github.com/tanqiangyes/lib-tv/internal/domain/plugin"

type MyPlugin struct{ enabled bool }

func New() *MyPlugin { return &MyPlugin{} }

func (p *MyPlugin) Descriptor() plugin.Descriptor {
    return plugin.Descriptor{
        ID: "my-content-source", Name: "我的内容源", Version: "1.0.0",
        Kinds: []plugin.Kind{plugin.KindContentSource},
    }
}

func (p *MyPlugin) OnEnable(ctx context.Context) error { p.enabled = true; return nil }
func (p *MyPlugin) OnDisable(ctx context.Context) error { p.enabled = false; return nil }

func (p *MyPlugin) Search(ctx context.Context, q string, page int) ([]plugin.ContentItem, error) {
    // 你的搜索逻辑
    return []plugin.ContentItem{{ID: "1", Title: "示例"}}, nil
}

func (p *MyPlugin) Resolve(ctx context.Context, itemID string) (plugin.Source, error) {
    // 你的取流逻辑
    return plugin.Source{URL: "https://example.com/video.mp4"}, nil
}
```

## 错误处理与隔离

- **超时**：所有插件方法调用统一 10s 超时（`CallSafe`）。
- **panic**：`recover()` 捕获，转换为 error，主程序不受影响。
- **禁用**：panic 后由 PluginManager 自动禁用（E-PLUGIN-020）。
- **错误返回**：插件返回 error 时 UI 显示本地化 Toast（E-PLUGIN-010）。

## 示例插件

内置示例插件位于 `internal/infrastructure/plugins/sample/`，演示完整的 ContentSourcePlugin 接入方式。

## 相关错误码

| 错误码 | 条件 | 用户提示 |
|--------|------|----------|
| E-PLUGIN-010 | 插件返回错误 | 插件执行失败 |
| E-PLUGIN-020 | 插件 panic（已隔离） | 插件异常已自动禁用 |

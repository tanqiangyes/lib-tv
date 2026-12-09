# 015 插件系统

> 来源：PRD US-018 / US-019，FR-22/23/24 ｜ SPEC §3.2, §5.4, D8 ｜ 阶段 P7 ｜ **类型：AFK**
> 涉及表：`plugins`（enabled、config_json） ｜ 涉及接口：`plugin.Plugin/ContentSource/MetadataProvider/LyricsProvider`、`PluginService/Manager`

## What to build

插件契约与运行时：`domain/plugin` 三类扩展接口（ContentSourcePlugin 搜索/取流、MetadataPlugin 补全、LyricsPlugin 歌词）+ `Descriptor`（ID/名称/版本/作者/能力/描述 i18n key）+ PluginManager（组合根显式注册、启停、ByKind 能力查询、调用统一 10s 超时 + `recover()` panic 自动禁用 + Toast E-PLUGIN-020）+ 启停状态持久化 `plugins` 表 + 内置示例 ContentSource 插件（从示例 URL 拉播放列表 → Resolve → 播放，端到端演示）+ 插件管理页（卡片：名称/版本/能力/作者/启停 Switch，禁用后对应功能入口即时消失）+ `docs/plugins.md` 接口文档（含"新插件 ≤200 行"的接入指南）。

## Acceptance criteria

- [ ] PluginManager 单测：注册/启停/ByKind/超时返回错误/panic 隔离（主程序存活）
- [ ] 禁用插件后其能力入口即时消失（人工验证 + 逻辑单测）
- [ ] 示例插件端到端可搜索并播放（人工验证）
- [ ] `docs/plugins.md` 完成：接口说明 + 生命周期 + 示例代码路径
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过
- [ ] migration 与业务代码同一 commit

## Blocked by

- #005（播放入口，供内容源插件 Resolve 后播放）

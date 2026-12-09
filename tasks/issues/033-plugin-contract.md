# 033 插件契约与 PluginManager

> 来源：PRD US-018，FR-22 ｜ SPEC §3.2, §5.4, D8 ｜ **类型：AFK** ｜ 涉及表：`plugins`（enabled、config_json） ｜ 涉及接口：`plugin.Plugin/ContentSource/MetadataProvider/LyricsProvider`、`PluginService/Manager`

## What to build

插件契约与运行时：`domain/plugin` 三类扩展接口 + `Descriptor`（ID/名称/版本/作者/能力/描述 i18n key）+ PluginManager（组合根显式注册、启停、ByKind 能力查询、调用统一 10s 超时 + `recover()` panic 自动禁用 + E-PLUGIN-020 Toast）+ 启停状态持久化 `plugins` 表。

## Acceptance criteria

- [ ] Manager 单测：注册/启停/ByKind/超时返回错误/panic 隔离（主程序存活）
- [ ] 禁用插件后 ByKind 查询即时排除（单测）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过，覆盖 ≥ 80%
- [ ] migration 与业务代码同一 commit

## Blocked by

- #001

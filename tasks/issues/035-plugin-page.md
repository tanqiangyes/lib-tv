# 035 插件管理页

> 来源：PRD US-019(页面部分)，FR-23 ｜ **类型：AFK** ｜ 涉及表：读 `plugins` ｜ 涉及接口：`PluginService.List/SetEnabled`

## What to build

插件管理页：插件卡片（名称/版本/能力 Tag/作者/描述）+ 启停 `Switch`（禁用后对应功能入口即时消失，如内容源搜索不再出现该源）+ 加载态 Skeleton + 无插件 Empty 状态。

## Acceptance criteria

- [ ] 人工验证：禁用插件后其功能入口即时消失、重新启用恢复
- [ ] 启停状态重启保持
- [ ] Empty/Skeleton 状态正确
- [ ] `go build ./...`、`go vet ./...` 通过

## Blocked by

- #034

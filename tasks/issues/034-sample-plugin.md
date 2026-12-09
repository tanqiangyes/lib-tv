# 034 示例内容源插件 + 接口文档

> 来源：PRD US-019(插件部分)，FR-24 ｜ SPEC §1.2-D8 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：实现 `ContentSourcePlugin`

## What to build

内置示例插件：从示例 URL 拉取可播放列表（Search/Resolve 两阶段），端到端演示"搜索 → 取流 → 播放"；同时产出 `docs/plugins.md` 接口文档（三类接口说明、生命周期、接入步骤、"新插件 ≤200 行"指南与示例代码）。

## Acceptance criteria

- [ ] 示例插件人工验证：搜索 → 播放端到端可用
- [ ] `docs/plugins.md` 完成：接口签名、生命周期、接入指南、示例
- [ ] 插件代码 ≤200 行（DX 指标验证）
- [ ] `go build ./...`、`go vet ./...` 通过

## Blocked by

- #033、#013

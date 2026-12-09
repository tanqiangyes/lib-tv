# 026 均衡器：mpv af 映射 + 预设 + 能力降级

> 来源：PRD US-013，FR-17 ｜ SPEC §5.4, §6.2 ｜ **类型：AFK** ｜ 涉及表：`settings`（equalizer.preset、自定义预设） ｜ 涉及接口：`Engine.SetEqualizer/ClearEqualizer`、`Capabilities.Equalizer`

## What to build

10 段均衡器（31Hz~16kHz，-12~+12dB）：mpv `af` 属性 lavfi `equalizer` 链映射；内置预设（平坦/流行/摇滚/古典/爵士/人声/低音增强）+ 自定义预设保存命名；EQ 设置 UI（`Slider` 组）；`Capabilities.Equalizer=false` 时 UI 置灰 + 本地化说明（能力降级显式化）。

## Acceptance criteria

- [ ] 频段/增益 → mpv af 字符串生成逻辑单测
- [ ] 预设切换即时生效、重启保持；自定义预设可保存/删除（存取单测）
- [ ] 能力降级置灰 + 说明（人工验证降级路径）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #010

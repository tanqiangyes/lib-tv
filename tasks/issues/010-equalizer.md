# 010 均衡器

> 来源：PRD US-013，FR-17 ｜ SPEC §5.4, §6.2 ｜ 阶段 P4 ｜ **类型：AFK**
> 涉及表：`settings`（equalizer.preset、自定义预设） ｜ 涉及接口：`Engine.SetEqualizer/ClearEqualizer`、`Capabilities.Equalizer`

## What to build

10 段均衡器（31Hz~16kHz，增益 -12~+12dB，lobe-mygo `Slider` 组 UI）+ 内置预设（平坦/流行/摇滚/古典/爵士/人声/低音增强）+ 自定义预设保存命名 + 映射 mpv `af` 属性 lavfi `equalizer` 链 + `Capabilities.Equalizer=false` 时 UI 置灰并显示本地化说明（能力降级显式化）。

## Acceptance criteria

- [ ] 预设切换即时生效，重启保持；自定义预设可保存/删除
- [ ] 引擎不支持 EQ 时：设置项置灰 + 本地化说明（人工验证降级路径）
- [ ] EQ 频段/增益映射 mpv af 字符串的生成逻辑单测
- [ ] 预设存取单测
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #005（音频播放与 engine 能力）

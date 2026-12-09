# 013 播放队列与四种模式

> 来源：PRD US-010，FR-11 ｜ SPEC §5.4 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：`PlaybackService`（队列/模式/Next/Prev/Subscribe）

## What to build

`PlaybackService` 队列管理：PlayQueue 组装、Next/Prev、四种模式（sequential 队尾即停 / loop_one 单曲重复 / loop_all 尾回头 / shuffle 洗牌队列 Fisher-Yates 且队列 ≥2 不连续重复）；EOF 事件驱动队列决策；`Subscribe()` 供 UI 订阅播放态。

## Acceptance criteria

- [ ] 四模式表驱动单测：队尾行为、单曲循环、循环回头、shuffle 防重复
- [ ] EOF → 队列决策 → Load 下一条的编排单测（fake engine）
- [ ] 人工验证：多文件连播、模式切换图标联动
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过，覆盖 ≥ 80%

## Blocked by

- #010

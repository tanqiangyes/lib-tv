# 011 历史与续播

> 来源：PRD US-017，FR-20/21 ｜ SPEC §5.4 ｜ 阶段 P6 ｜ **类型：AFK**
> 涉及表：`play_progress`、`play_history` ｜ 涉及接口：`HistoryService.Record/ResumePoint/Recent/ClearAll`

## What to build

播放进度每 5 秒节流落库（暂停时、切歌/退出前强制落库）+ `ResumePoint` 规则（`30s < position < duration-10s && !finished` 命中）+ 播放页"从 xx:xx 继续 / 从头播放"双按钮提示 + 最近播放页（时间倒序、封面+名称+时间、清空历史确认 Modal）。

## Acceptance criteria

- [ ] 续播条件边界单测：29s（不提示）/30s（提示）/播完 finished（不提示）/接近结尾（不提示）
- [ ] 人工验证：中断后重开同媒体出现续播提示且位置正确
- [ ] 最近播放倒序正确；清空历史有确认弹窗且级联清理进度
- [ ] 进度落库节流验证（不每帧写库）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过
- [ ] migration 与业务代码同一 commit

## Blocked by

- #005（播放事件流）

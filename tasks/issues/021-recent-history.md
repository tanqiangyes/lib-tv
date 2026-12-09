# 021 最近播放页：历史记录 + 清空

> 来源：PRD US-017，FR-21 ｜ **类型：AFK** ｜ 涉及表：`play_history` ｜ 涉及接口：`HistoryService.Record/Recent/ClearAll`

## What to build

"最近播放"页：按时间倒序展示（封面 + 名称 + 播放时间），点击条目播放；清空历史按钮（确认 Modal，级联清理进度）；播放时自动写入历史（每次播放一条记录）。

## Acceptance criteria

- [ ] 播放后历史自动出现且倒序正确（单测）
- [ ] 清空有确认弹窗，级联删除进度（单测）
- [ ] 点击历史条目可播放；空历史显示 Empty
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过
- [ ] migration 与业务代码同一 commit

## Blocked by

- #016

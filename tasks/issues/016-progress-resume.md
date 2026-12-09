# 016 播放进度落库与"继续播放"提示

> 来源：PRD US-017(核心)，FR-20 ｜ SPEC §5.4 ｜ **类型：AFK** ｜ 涉及表：`play_progress` ｜ 涉及接口：进度节流器、`ResumePoint` 规则

## What to build

播放进度每 5 秒节流落库（暂停时、切歌/退出前强制落库）；`ResumePoint` 规则：`30s < position < duration-10s && !finished` 命中；重新打开命中媒体时播放页显示"从 xx:xx 继续 / 从头播放"双按钮（可设置关闭提示）。

## Acceptance criteria

- [ ] 续播条件边界单测：29s（不提示）/30s（提示）/finished（不提示）/接近结尾（不提示）
- [ ] 落库节流验证（非每帧写库）；切歌前强制保存
- [ ] 人工验证：中断 → 重开 → 续播位置正确
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过
- [ ] migration 与业务代码同一 commit

## Blocked by

- #011

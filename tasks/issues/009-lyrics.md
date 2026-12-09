# 009 歌词

> 来源：PRD US-012，FR-16 ｜ SPEC §5.4 ｜ 阶段 P4 ｜ **类型：AFK**
> 涉及表：无 ｜ 涉及接口：`infrastructure/lyrics`（纯函数解析）、音频页歌词组件

## What to build

.lrc 歌词解析（多时间戳行、`[offset:]` 标签、畸形时间戳容错跳过）+ 音频页歌词区逐行滚动、当前行 accent 高亮 + 放大动效 + 二分查找当前行 + 点击歌词行 seek 跳转 + 无歌词 Empty 占位（本地化文案）+ 手动指定歌词文件入口。播放进度变化驱动滚动（复用 Progress 事件）。

## Acceptance criteria

- [ ] lrc 解析单测：多时间戳、offset、畸形行容错、空文件
- [ ] 人工验证：逐行滚动与播放同步、当前行高亮动效、点击行跳转正确
- [ ] 无歌词时显示本地化 Empty 占位
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #005（音频播放）

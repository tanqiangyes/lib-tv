# 025 字幕样式设置：映射 mpv 属性

> 来源：PRD US-011(样式部分)，FR-15 ｜ **类型：AFK** ｜ 涉及表：`settings`（subtitle.style） ｜ 涉及接口：mpv 字幕属性映射

## What to build

字幕样式设置面板：字号、颜色、描边宽度、位置偏移，调整实时生效（映射 mpv `sub-font-size`/`sub-color`/`sub-border-color`/`sub-pos` 等属性），设置持久化并在后续播放自动应用。

## Acceptance criteria

- [ ] 样式调整实时可见（人工验证）
- [ ] 重启后样式保持，新播放自动应用
- [ ] 属性映射生成逻辑单测（各字段→mpv 属性串）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #024

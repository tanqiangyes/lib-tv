# 023 歌词显示：逐行滚动高亮 + 点击跳转

> 来源：PRD US-012，FR-16 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：`LyricsProvider` 端口（供插件扩展）

## What to build

音频页歌词区：自动加载与音频同名同目录 .lrc；逐行滚动、当前行 accent 高亮 + 放大动效（Progress 事件驱动二分查找）；点击歌词行 seek 跳转；无歌词显示本地化 Empty 占位；支持手动指定歌词文件；预留 `LyricsProvider` 端口（插件歌词源接入点）。

## Acceptance criteria

- [ ] 人工验证：滚动与播放同步、当前行高亮动效、点击行跳转正确
- [ ] 手动指定歌词生效；无歌词 Empty 文案四语言
- [ ] `go build ./...`、`go vet ./...` 通过

## Blocked by

- #015、#022

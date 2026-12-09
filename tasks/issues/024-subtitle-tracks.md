# 024 字幕轨道：同名发现 + 切换 + 手动加载

> 来源：PRD US-011(轨道部分)，FR-14 ｜ SPEC §1.2-D12 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：`Engine.AddSubtitle/ClearSubtitles`

## What to build

外挂字幕轨道管理：播放视频时自动发现同目录同名/近似名字幕（.srt/.ass/.ssa/.vtt，大小写不敏感）并自动加载；播放页字幕菜单：多轨道切换、关闭、手动选择字幕文件（文件对话框）；渲染完全委托 libmpv（sub-add）。

## Acceptance criteria

- [ ] 同名字幕自动加载并显示（人工验证 srt + ass）
- [ ] 多轨道切换、关闭即时生效；手动加载生效
- [ ] 同名发现规则单测（多扩展名、大小写、多候选排序）
- [ ] `go build ./...`、`go vet ./...` 通过

## Blocked by

- #011

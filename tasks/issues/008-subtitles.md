# 008 字幕

> 来源：PRD US-011，FR-14/15 ｜ SPEC §1.2-D12, §5.4 ｜ 阶段 P4 ｜ **类型：AFK**
> 涉及表：`settings`（subtitle.style） ｜ 涉及接口：`Engine.AddSubtitle/ClearSubtitles`、字幕样式映射

## What to build

外挂字幕全流程：自动发现与视频同目录同名字幕（.srt/.ass/.ssa/.vtt，多字幕入轨道列表）+ 播放页字幕菜单（手动加载字幕文件对话框、轨道切换、关闭）+ 样式设置（字号/颜色/描边/位置偏移）映射为 mpv 属性（sub-font-size 等），实时生效并持久化。渲染完全委托 libmpv（D12），不自建渲染器。

## Acceptance criteria

- [ ] 播放含同名字幕的视频自动加载并显示
- [ ] 多轨道可切换、可关闭，人工验证
- [ ] 样式调整实时生效，重启保持
- [ ] 字幕与播放进度同步（seek 后无错位）
- [ ] 同名字幕发现规则单测（多扩展名、大小写、多候选排序）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #004（视频播放）

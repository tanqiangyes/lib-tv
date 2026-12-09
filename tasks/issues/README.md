# 任务票索引（Issue Tracker）

> 来源：`tasks/prd-libtv-media-player.md`（PRD）+ `tasks/spec-libtv-media-player.md`（SPEC）
> **GitHub Issues 已同步**：https://github.com/tanqiangyes/lib-tv/issues —— 本地 001~040 ↔ GitHub #19~#58（旧 #1~#18 已拆分关闭），状态以 GitHub 为准
> 提交节奏：每张票一个功能、一条 commit（`feat(main): <简述>`），涉及表/接口变更必写正文。
> 类型：**AFK** = 可无人值守实施；**HITL** = 需人工评审/决策后关闭。

## 基础底座（001~008）

| # | 功能票 | GitHub | 类型 | 阻塞于 | 覆盖 |
|---|--------|--------|------|--------|------|
| 001 | [项目骨架](001-skeleton.md) | [#19](https://github.com/tanqiangyes/lib-tv/issues/19) | AFK | — | US-001 |
| 002 | [主框架导航](002-app-shell-nav.md) | [#20](https://github.com/tanqiangyes/lib-tv/issues/20) | **HITL** | 001 | US-004 |
| 003 | [主题系统](003-theme-system.md) | [#21](https://github.com/tanqiangyes/lib-tv/issues/21) | AFK | 001 | US-002 |
| 004 | [i18n 框架](004-i18n-framework.md) | [#22](https://github.com/tanqiangyes/lib-tv/issues/22) | AFK | 001 | US-003 |
| 005 | [SQLite 底座](005-sqlite-foundation.md) | [#23](https://github.com/tanqiangyes/lib-tv/issues/23) | AFK | 001 | US-020 |
| 006 | [设置页闭环](006-settings-language-theme.md) | [#24](https://github.com/tanqiangyes/lib-tv/issues/24) | AFK | 004, 005 | US-003/020 |
| 007 | [Toast 错误总线](007-toast-error-bus.md) | [#25](https://github.com/tanqiangyes/lib-tv/issues/25) | AFK | 004 | FR-27 |
| 008 | [mpv surface spike](008-mpv-surface-spike.md) | [#26](https://github.com/tanqiangyes/lib-tv/issues/26) | **HITL** | 002 | SPEC 11.1 |

## 播放核心（009~016）

| # | 功能票 | GitHub | 类型 | 阻塞于 | 覆盖 |
|---|--------|--------|------|--------|------|
| 009 | [PlayerEngine 契约](009-player-engine-contract.md) | [#27](https://github.com/tanqiangyes/lib-tv/issues/27) | AFK | 001 | FR-9 |
| 010 | [mpv 适配器](010-mpv-adapter.md) | [#28](https://github.com/tanqiangyes/lib-tv/issues/28) | AFK | 008, 009 | FR-1/2 |
| 011 | [视频播放页 MVP](011-video-page-mvp.md) | [#29](https://github.com/tanqiangyes/lib-tv/issues/29) | AFK | 006, 010 | US-008 |
| 012 | [视频控制栏](012-video-controls.md) | [#30](https://github.com/tanqiangyes/lib-tv/issues/30) | AFK | 011 | FR-13/18 |
| 013 | [播放队列与四模式](013-queue-play-modes.md) | [#31](https://github.com/tanqiangyes/lib-tv/issues/31) | AFK | 010 | FR-11 |
| 014 | [倍速档位](014-playback-speed.md) | [#32](https://github.com/tanqiangyes/lib-tv/issues/32) | AFK | 011 | FR-10 |
| 015 | [音频正在播放页](015-audio-now-playing.md) | [#33](https://github.com/tanqiangyes/lib-tv/issues/33) | AFK | 013 | US-009 |
| 016 | [进度落库与续播](016-progress-resume.md) | [#34](https://github.com/tanqiangyes/lib-tv/issues/34) | AFK | 011 | FR-20 |

## 媒体库（017~021）

| # | 功能票 | GitHub | 类型 | 阻塞于 | 覆盖 |
|---|--------|--------|------|--------|------|
| 017 | [扫描引擎](017-scan-engine.md) | [#35](https://github.com/tanqiangyes/lib-tv/issues/35) | AFK | 005 | FR-5 |
| 018 | [封面与元数据](018-metadata-covers.md) | [#36](https://github.com/tanqiangyes/lib-tv/issues/36) | AFK | 017 | FR-8 |
| 019 | [媒体库浏览页](019-library-browse.md) | [#37](https://github.com/tanqiangyes/lib-tv/issues/37) | AFK | 013, 017, 018 | US-006 |
| 020 | [详情 Drawer](020-detail-drawer.md) | [#38](https://github.com/tanqiangyes/lib-tv/issues/38) | AFK | 019 | US-007 |
| 021 | [最近播放页](021-recent-history.md) | [#39](https://github.com/tanqiangyes/lib-tv/issues/39) | AFK | 016 | FR-21 |

## 音频增强（022~026）

| # | 功能票 | GitHub | 类型 | 阻塞于 | 覆盖 |
|---|--------|--------|------|--------|------|
| 022 | [lrc 解析器](022-lrc-parser.md) | [#40](https://github.com/tanqiangyes/lib-tv/issues/40) | AFK | 001 | FR-16 |
| 023 | [歌词显示](023-lyrics-display.md) | [#41](https://github.com/tanqiangyes/lib-tv/issues/41) | AFK | 015, 022 | FR-16 |
| 024 | [字幕轨道](024-subtitle-tracks.md) | [#42](https://github.com/tanqiangyes/lib-tv/issues/42) | AFK | 011 | FR-14 |
| 025 | [字幕样式](025-subtitle-style.md) | [#43](https://github.com/tanqiangyes/lib-tv/issues/43) | AFK | 024 | FR-15 |
| 026 | [均衡器](026-equalizer.md) | [#44](https://github.com/tanqiangyes/lib-tv/issues/44) | AFK | 010 | FR-17 |

## 网络直播（027~030）

| # | 功能票 | GitHub | 类型 | 阻塞于 | 覆盖 |
|---|--------|--------|------|--------|------|
| 027 | [网络流播放](027-network-streams.md) | [#45](https://github.com/tanqiangyes/lib-tv/issues/45) | AFK | 010 | FR-3 |
| 028 | [m3u 解析导入](028-m3u-import.md) | [#46](https://github.com/tanqiangyes/lib-tv/issues/46) | AFK | 005 | FR-4 |
| 029 | [直播源浏览页](029-iptv-browse.md) | [#47](https://github.com/tanqiangyes/lib-tv/issues/47) | AFK | 027, 028 | US-015 |
| 030 | [收藏与换源](030-channel-favorite-source.md) | [#48](https://github.com/tanqiangyes/lib-tv/issues/48) | AFK | 029 | US-015 |

## 列表与插件（031~035）

| # | 功能票 | GitHub | 类型 | 阻塞于 | 覆盖 |
|---|--------|--------|------|--------|------|
| 031 | [播放列表服务](031-playlist-service.md) | [#49](https://github.com/tanqiangyes/lib-tv/issues/49) | AFK | 005 | FR-19 |
| 032 | [播放列表页](032-playlist-ui.md) | [#50](https://github.com/tanqiangyes/lib-tv/issues/50) | AFK | 031, 019 | US-016 |
| 033 | [插件契约与 Manager](033-plugin-contract.md) | [#51](https://github.com/tanqiangyes/lib-tv/issues/51) | AFK | 001 | FR-22 |
| 034 | [示例插件+文档](034-sample-plugin.md) | [#52](https://github.com/tanqiangyes/lib-tv/issues/52) | AFK | 033, 013 | FR-24 |
| 035 | [插件管理页](035-plugin-page.md) | [#53](https://github.com/tanqiangyes/lib-tv/issues/53) | AFK | 034 | FR-23 |

## 系统收尾（036~040）

| # | 功能票 | GitHub | 类型 | 阻塞于 | 覆盖 |
|---|--------|--------|------|--------|------|
| 036 | [设置中心完整化](036-settings-center.md) | [#54](https://github.com/tanqiangyes/lib-tv/issues/54) | AFK | 006 | FR-28 |
| 037 | [全局快捷键](037-global-hotkeys.md) | [#55](https://github.com/tanqiangyes/lib-tv/issues/55) | AFK | 036, 013 | FR-29 |
| 038 | [迷你模式](038-mini-mode.md) | [#56](https://github.com/tanqiangyes/lib-tv/issues/56) | AFK | 015 | FR-30 |
| 039 | [Result 页与长任务](039-result-progress.md) | [#57](https://github.com/tanqiangyes/lib-tv/issues/57) | AFK | 007 | FR-27 |
| 040 | [全量验收核对](040-final-acceptance.md) | [#58](https://github.com/tanqiangyes/lib-tv/issues/58) | AFK | 全部 | FR 全量 |

## 依赖图（关键路径）

```
001 ─┬─▶ 002 ─▶ 008 ─▶ 010 ─┬─▶ 011 ─┬─▶ 012 / 014 / 016 / 024
     │                      │        ├─▶ 013 ─┬─▶ 015 ─▶ 023 / 038
     ├─▶ 003                │        │         └─▶ 034(插件演示)
     ├─▶ 004 ─▶ 006         ├─▶ 026  └─▶ 027 ─▶ 029 ─▶ 030
     ├─▶ 005 ─▶ 006         │
     ├─▶ 007 ─▶ 039         └─▶ 013 ─▶ 019 ─▶ 020
     └─▶ 009 ─┘
005 ─▶ 017 ─▶ 018 ─▶ 019 ；005 ─▶ 028 ─▶ 029 ；005 ─▶ 031 ─▶ 032
001 ─▶ 022 ；004 ─▶ 025/036 ；036 ─▶ 037 ；033 ─▶ 034 ─▶ 035
040 依赖全部
```

## 通用验收（每票默认含）

- [ ] `go build ./...`、`go vet ./...` 通过
- [ ] 新增/修改逻辑单测覆盖 ≥ 80%，`go test ./...` 全绿
- [ ] UI 变更运行 `go run ./cmd/libtv` 人工验证
- [ ] commit：`feat(main): <简述>`，正文说明改动与原因
- [ ] 完成后关闭对应 GitHub issue 并更新本表状态列

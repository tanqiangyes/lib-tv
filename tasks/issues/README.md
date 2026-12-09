# 任务票索引（Issue Tracker）

> 来源：`tasks/prd-libtv-media-player.md`（PRD）+ `tasks/spec-libtv-media-player.md`（SPEC）
> **GitHub Issues 已同步**：https://github.com/tanqiangyes/lib-tv/issues （#1~#18 与本地票一一对应，状态以 GitHub 为准）
> 提交节奏：每张票一条 commit（`feat(main): <简述>`），涉及表/接口变更必写正文。
> 类型：**AFK** = 可无人值守实施；**HITL** = 需人工评审/决策后关闭。

| # | 票 | GitHub | 类型 | 阻塞于 | 覆盖 US | 状态 |
|---|----|--------|------|--------|---------|------|
| 001 | [应用骨架与主框架](001-app-skeleton-shell.md) | [#1](https://github.com/tanqiangyes/lib-tv/issues/1) | HITL | — | US-001/002/004 | todo |
| 002 | [i18n 四语言与设置最小闭环](002-i18n-settings.md) | [#2](https://github.com/tanqiangyes/lib-tv/issues/2) | AFK | 001 | US-003/020 | todo |
| 003 | [mpv 视频 surface spike](003-mpv-surface-spike.md) | [#3](https://github.com/tanqiangyes/lib-tv/issues/3) | HITL | 001 | SPEC 11.1 | todo |
| 004 | [视频播放核心](004-video-playback-core.md) | [#4](https://github.com/tanqiangyes/lib-tv/issues/4) | AFK | 002, 003 | US-008/010 | todo |
| 005 | [音频播放与队列模式](005-audio-queue-modes.md) | [#5](https://github.com/tanqiangyes/lib-tv/issues/5) | AFK | 004 | US-009/010 | todo |
| 006 | [媒体库扫描与浏览闭环](006-library-scan-browse.md) | [#6](https://github.com/tanqiangyes/lib-tv/issues/6) | AFK | 002, 004 | US-005/006 | todo |
| 007 | [详情与元数据](007-metadata-detail.md) | [#7](https://github.com/tanqiangyes/lib-tv/issues/7) | AFK | 006 | US-007 | todo |
| 008 | [字幕](008-subtitles.md) | [#8](https://github.com/tanqiangyes/lib-tv/issues/8) | AFK | 004 | US-011 | todo |
| 009 | [歌词](009-lyrics.md) | [#9](https://github.com/tanqiangyes/lib-tv/issues/9) | AFK | 005 | US-012 | todo |
| 010 | [均衡器](010-equalizer.md) | [#10](https://github.com/tanqiangyes/lib-tv/issues/10) | AFK | 005 | US-013 | todo |
| 011 | [历史与续播](011-history-resume.md) | [#11](https://github.com/tanqiangyes/lib-tv/issues/11) | AFK | 005 | US-017 | todo |
| 012 | [播放列表](012-playlists.md) | [#12](https://github.com/tanqiangyes/lib-tv/issues/12) | AFK | 006 | US-016 | todo |
| 013 | [网络流播放](013-network-streams.md) | [#13](https://github.com/tanqiangyes/lib-tv/issues/13) | AFK | 004 | US-014 | todo |
| 014 | [IPTV 直播源](014-iptv.md) | [#14](https://github.com/tanqiangyes/lib-tv/issues/14) | AFK | 013 | US-015 | todo |
| 015 | [插件系统](015-plugins.md) | [#15](https://github.com/tanqiangyes/lib-tv/issues/15) | AFK | 005 | US-018/019 | todo |
| 016 | [设置中心与全局快捷键](016-settings-hotkeys.md) | [#16](https://github.com/tanqiangyes/lib-tv/issues/16) | AFK | 002 | US-020/021 | todo |
| 017 | [迷你模式](017-mini-mode.md) | [#17](https://github.com/tanqiangyes/lib-tv/issues/17) | AFK | 005 | US-022 | todo |
| 018 | [统一反馈收尾](018-feedback-polish.md) | [#18](https://github.com/tanqiangyes/lib-tv/issues/18) | AFK | 001~017 | US-023 | todo |

## 依赖图（关键路径）

```
001 ─┬─▶ 002 ─┬─▶ 006 ─┬─▶ 007
     │        │        └─▶ 012
     └─▶ 003 ─▶ 004 ─┬─▶ 005 ─┬─▶ 009/010/011/015/017
                     ├─▶ 006  │
                     ├─▶ 008  └─▶ 013 ─▶ 014
                     └─▶ 013
016 独立于播放线 ｜ 018 收尾依赖全部
```

## 通用验收（每票默认含）

- [ ] `go build ./...`、`go vet ./...` 通过
- [ ] 新增/修改逻辑单测覆盖 ≥ 80%，`go test ./...` 全绿
- [ ] UI 变更运行 `go run ./cmd/libtv` 人工验证
- [ ] commit：`feat(main): <简述>`，正文说明改动与原因
- [ ] 完成后关闭对应 GitHub issue 并更新本表状态列

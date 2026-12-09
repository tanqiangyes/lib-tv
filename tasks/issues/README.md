# 任务票索引（Issue Tracker）

> 来源：`tasks/prd-libtv-media-player.md`（PRD）+ `tasks/spec-libtv-media-player.md`（SPEC）
> 提交节奏：每张票一条 commit（`feat(master): <简述>`），涉及表/接口变更必写正文。
> 类型：**AFK** = 可无人值守实施；**HITL** = 需人工评审/决策后关闭。

| # | 票 | 类型 | 阻塞于 | 覆盖 US | 状态 |
|---|----|------|--------|---------|------|
| 001 | [应用骨架与主框架](001-app-skeleton-shell.md) | HITL | — | US-001/002/004 | todo |
| 002 | [i18n 四语言与设置最小闭环](002-i18n-settings.md) | AFK | 001 | US-003/020 | todo |
| 003 | [mpv 视频 surface spike](003-mpv-surface-spike.md) | HITL | 001 | SPEC 11.1 | todo |
| 004 | [视频播放核心](004-video-playback-core.md) | AFK | 002, 003 | US-008/010 | todo |
| 005 | [音频播放与队列模式](005-audio-queue-modes.md) | AFK | 004 | US-009/010 | todo |
| 006 | [媒体库扫描与浏览闭环](006-library-scan-browse.md) | AFK | 002, 004 | US-005/006 | todo |
| 007 | [详情与元数据](007-metadata-detail.md) | AFK | 006 | US-007 | todo |
| 008 | [字幕](008-subtitles.md) | AFK | 004 | US-011 | todo |
| 009 | [歌词](009-lyrics.md) | AFK | 005 | US-012 | todo |
| 010 | [均衡器](010-equalizer.md) | AFK | 005 | US-013 | todo |
| 011 | [历史与续播](011-history-resume.md) | AFK | 005 | US-017 | todo |
| 012 | [播放列表](012-playlists.md) | AFK | 006 | US-016 | todo |
| 013 | [网络流播放](013-network-streams.md) | AFK | 004 | US-014 | todo |
| 014 | [IPTV 直播源](014-iptv.md) | AFK | 013 | US-015 | todo |
| 015 | [插件系统](015-plugins.md) | AFK | 005 | US-018/019 | todo |
| 016 | [设置中心与全局快捷键](016-settings-hotkeys.md) | AFK | 002 | US-020/021 | todo |
| 017 | [迷你模式](017-mini-mode.md) | AFK | 005 | US-022 | todo |
| 018 | [统一反馈收尾](018-feedback-polish.md) | AFK | 001~017 | US-023 | todo |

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
- [ ] commit：`feat(master): <简述>`，正文说明改动与原因

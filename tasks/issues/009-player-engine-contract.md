# 009 PlayerEngine 领域接口 + 播放状态机 + 事件模型

> 来源：PRD US-008/010(部分) ｜ SPEC §3.2, §5.3 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：`playback.Engine`、`playback.Event`、`PlaybackState`

## What to build

domain 层播放契约：`Engine` 接口（Load/Play/Pause/Toggle/Stop/Seek/Position/Duration/SetVolume/SetMute/SetSpeed/Subtitles/EQ/Capabilities/Events/Close）+ 状态机（Idle→Loading→Playing⇄Paused→Ended/Error，含 30s 超时与 EndFile 事件）+ 事件模型（StateChanged/Progress/EndOfFile/Error/TracksChanged）。附 fake engine 实现用于上层测试。

## Acceptance criteria

- [ ] 状态机归一单测：事件序列 → 状态（含超时 30s→Error、EndFile(error)→Error、EOF→Ended）
- [ ] fake engine 驱动上层服务测试可行
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过，覆盖 ≥ 80%

## Blocked by

- #001

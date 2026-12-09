# 004 视频播放核心

> 来源：PRD US-008 / US-010(部分)，FR-9/12/13/18 ｜ SPEC §2.3, §3.2, §5.3, D1/D2/D11/D12 ｜ 阶段 P2 ｜ **类型：AFK**
> 涉及表：无（进度落库在 #011） ｜ 涉及接口：`playback.Engine`、`playback.Event`、`VideoSurface`

## What to build

纵贯打通视频播放：`domain/playback` 定义 Engine 接口/状态机/事件（Idle→Loading→Playing⇄Paused→Ended/Error）+ `infrastructure/engine/mpv` 适配器（purego 加载、事件泵 WaitEvent→channel、`time-pos` 250ms 节流观察）+ viewmodel 信号桥 + 视频播放页（沉浸式布局、悬浮控制栏：播放/暂停、进度拖拽 seek、时间显示、音量、全屏；鼠标静止 3s 自动隐藏、移动唤起；双击/F11 全屏；状态切换中央动效）。

## Acceptance criteria

- [ ] 本地 mp4/mkv 可播放：暂停/继续、拖拽 seek、音量、F11 与双击全屏人工验证
- [ ] 控制栏自动隐藏/唤起行为正确
- [ ] 状态机归一逻辑单测（事件序列 → 状态，含超时 30s → Error、EndFile → 队列决策点）
- [ ] engine 适配器集成测试（`-tags integration`，无 libmpv 环境 `t.Skip`）
- [ ] engine 命令单 goroutine 访问（无数据竞争，`go test -race` 通过）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #002（i18n/设置）、#003（surface 方案确定）

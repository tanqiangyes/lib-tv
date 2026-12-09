# 010 mpv 适配器：purego 加载 + 事件泵

> 来源：SPEC §1.2-D1/D2 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：实现 `playback.Engine`

## What to build

`infrastructure/engine/mpv`：go-mpv（`nocgo`/purego 动态加载 libmpv-2.dll）封装——Init/配置选项（vo/ao/hwdec）、Load(loadfile)、控制命令、属性设置（volume/speed/sub/af）、事件泵（WaitEvent→goroutine→PlaybackEvent channel，`time-pos` 250ms 节流观察）、VideoSurface attach、Close 生命周期。命令单 goroutine 访问。

## Acceptance criteria

- [ ] integration 测试（`-tags integration`）真实加载 libmpv 播放 testdata 样例；无 libmpv 环境 `t.Skip`
- [ ] `go test -race` 无数据竞争
- [ ] 事件泵节流验证（250ms Progress 频率）
- [ ] purego 加载失败 → E-ENGINE-010（缺 dll 场景）
- [ ] `go build ./...`、`go vet ./...` 通过

## Blocked by

- #008、#009

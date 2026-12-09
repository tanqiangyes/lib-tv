# 005 音频播放与队列模式

> 来源：PRD US-009 / US-010，FR-9/10/11/12 ｜ SPEC §5.4, D11 ｜ 阶段 P2 ｜ **类型：AFK**
> 涉及表：无 ｜ 涉及接口：`PlaybackService`（队列/模式/订阅）

## What to build

`PlaybackService`：队列组装、PlayQueue/Next/Prev、四种播放模式（sequential/loop_one/loop_all/shuffle，shuffle 用洗牌队列避免连续重复）、倍速档位（0.25×~4.0× 校验）、音量 0-100/静音、10s 快进快退（按钮+方向键）、`Subscribe()` 事件订阅。音频"正在播放"页：大封面 + 歌名/艺术家、底部控制区、播放队列 `DraggablePanel`、背景随封面虚化渐变。

## Acceptance criteria

- [ ] 四种模式表驱动单测：队尾行为、单曲循环、列表循环回头、shuffle（队列 ≥2 不连续重复）
- [ ] 倍速档位校验（非法值报错）、音量边界（0/100）单测
- [ ] 人工验证：本地 mp3/flac 播放、模式切换、倍速即时生效、队列面板与上/下一首
- [ ] 音频页视觉人工验证（封面、虚化背景、队列展开）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过，改动代码覆盖 ≥ 80%

## Blocked by

- #004（Engine 可用）

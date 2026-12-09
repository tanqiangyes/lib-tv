# 038 迷你模式

> 来源：PRD US-022，FR-30 ｜ SPEC §5.5 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：engine 重新 `Attach(surface)`、MyGo 多窗口

## What to build

迷你模式：紧凑窗口（≤420×120）显示封面、歌名、核心控制（播放/暂停、上/下一、进度）；迷你与完整模式共享同一 PlaybackService/engine 实例，切换时 engine 重新 Attach 到目标窗口 surface，播放不中断；迷你窗口可拖动位置、一键还原完整模式。

## Acceptance criteria

- [ ] 人工验证：完整 ⇄ 迷你切换播放连续不中断
- [ ] 两侧控制状态双向同步
- [ ] 迷你窗口可拖动、可还原
- [ ] `go build ./...`、`go vet ./...` 通过

## Blocked by

- #015

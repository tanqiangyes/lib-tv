# 037 全局快捷键

> 来源：PRD US-021，FR-29 ｜ **类型：AFK** ｜ 涉及表：`settings`（hotkeys） ｜ 涉及接口：mygo global shortcuts API

## What to build

全局快捷键（应用后台也生效）：播放/暂停、音量+/-、上一/下一、迷你模式切换；应用内快捷键（空格暂停、方向键 seek、F11 全屏）；设置页快捷键查看与重新绑定；保存时全表查重冲突报 E-HOTKEY-010（本地化提示）。

## Acceptance criteria

- [ ] 全局快捷键人工验证（应用最小化到后台仍可控制）
- [ ] 重绑定生效并持久化；冲突检测返回本地化错误（单测）
- [ ] 应用内快捷键（空格/方向键/F11）人工验证
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #036、#013

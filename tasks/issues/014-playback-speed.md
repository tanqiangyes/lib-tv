# 014 倍速档位控制

> 来源：PRD US-010，FR-10 ｜ **类型：AFK** ｜ 涉及表：`settings`（playback.default_speed） ｜ 涉及接口：`Engine.SetSpeed`

## What to build

倍速功能：档位菜单（0.25×/0.5×/0.75×/1.0×/1.25×/1.5×/2.0×/3.0×/4.0×）即时生效；非法值校验报错；默认倍速设置项持久化并在加载媒体时应用。

## Acceptance criteria

- [ ] 倍速切换即时生效（人工验证音调语速变化）
- [ ] 非法倍速值返回校验错误（单测）
- [ ] 默认倍速设置重启保持，新播放自动应用
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #011

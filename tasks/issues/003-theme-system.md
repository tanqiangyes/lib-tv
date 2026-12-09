# 003 主题系统：Lobe tokens + 明暗跟随 + accent

> 来源：PRD US-002 ｜ SPEC §1.2-D3, §6 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：`theme.Apply` 接入封装

## What to build

全局视觉规范落地：所有视图经 `theme.TokensOf(c)` 读取颜色/圆角/字号/阴影，禁止散落硬编码色值；确定 accent 主色与渐变强调（主按钮、选中态）；明暗主题跟随系统外观自动切换；封装统一的组件样式 helper 供各页面复用。

## Acceptance criteria

- [ ] 明/暗模式下主要控件人工检查对比度协调
- [ ] accent 渐变在主按钮与选中态生效
- [ ] 系统切换明暗时应用即时跟随
- [ ] `go build ./...`、`go vet ./...` 通过

## Blocked by

- #001

# 006 设置页闭环：语言/主题切换即时生效

> 来源：PRD US-003 / US-020(部分) ｜ SPEC §4.2 ｜ **类型：AFK** ｜ 涉及表：`settings` ｜ 涉及接口：`SettingsService.Typed()`

## What to build

设置页最小版（lobe-mygo 表单组件）：语言选择（跟随系统/zh-Hans/en/ja/ko）与主题选择（跟随/浅色/深色）。切换后全部界面文案与主题即时生效，重启保持（持久化经 #005）。

## Acceptance criteria

- [ ] 切换语言 → 全部界面文案（含 lobe-mygo 组件内置文案）即时生效，无需重启
- [ ] 切换主题即时生效，重启保持
- [ ] "跟随系统"模式下系统切换即时联动
- [ ] 人工验证四种语言下主要页面文案正确
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #004、#005

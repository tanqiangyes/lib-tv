# 004 i18n 框架：四语言包 + 构建期键校验

> 来源：PRD US-003 ｜ SPEC §1.2-D9 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：MyGo catalogs、`scripts/check_i18n.go`

## What to build

MyGo catalogs 机制接入：`catalogs/{zh-Hans,en,ja,ko}.json` 四语言包（`libtv.*` 键空间），主框架全部文案迁移为 key；`scripts/check_i18n.go` 构建期校验四语言键集一致（缺失即失败）；lobe-mygo 组件内置文案随应用语言自动跟随。

## Acceptance criteria

- [ ] 四语言包键集一致，`check_i18n` 对缺失键报错并可进 CI
- [ ] 主框架无硬编码用户可见文案
- [ ] 手动改 catalogs 语言验证界面文案切换正确
- [ ] `go build ./...`、`go vet ./...` 通过

## Blocked by

- #001

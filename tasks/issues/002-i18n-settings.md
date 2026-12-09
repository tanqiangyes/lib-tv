# 002 i18n 四语言与设置最小闭环

> 来源：PRD US-003 / US-020(部分) ｜ SPEC §1.2-D9, §3.1, §4.2 ｜ 阶段 P0/P1 ｜ **类型：AFK**
> 涉及表：`settings`（migration 0001 中一并建立 `schema_migrations`） ｜ 涉及接口：`SettingsService`、迁移器

## What to build

端到端打通"设置能存取、界面能翻译"：MyGo catalogs 机制接入 `catalogs/{zh-Hans,en,ja,ko}.json` 四语言包（`libtv.*` 键空间）+ `scripts/check_i18n.go` 构建期键集一致性校验 + SQLite（`modernc.org/sqlite`，WAL）+ 嵌入式迁移器（`go:embed`，仅前进式，单事务/文件）+ `settings` 表 + `SettingsService`（内存快照 + 变更写库）+ 设置页最小版（语言/主题选择，`Select` 组件）。

主框架全部文案改为 i18n key；lobe-mygo 组件内置文案随应用语言自动跟随。

## Acceptance criteria

- [ ] 四语言包键集一致；`check_i18n` 对缺失键报错（缺失键即失败）
- [ ] 设置页切换语言 → 全部界面文案即时生效，无需重启
- [ ] 切换主题（浅/深/跟随）即时生效，重启后保持
- [ ] 迁移器幂等：重复启动不重复执行；迁移失败回滚事务并报 E-DB-010
- [ ] settings 仓储与键存取单测（内存 SQLite）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过，改动代码覆盖 ≥ 80%

## Blocked by

- #001（主框架与组合根）

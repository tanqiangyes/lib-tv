# 005 SQLite 存储底座：驱动 + 迁移器 + SettingsService

> 来源：PRD US-020(部分) ｜ SPEC §1.2-D4, §3.1, §3.3 ｜ **类型：AFK** ｜ 涉及表：`schema_migrations`、`settings` ｜ 涉及接口：`SettingsService`、迁移器

## What to build

本地存储底座：`modernc.org/sqlite`（纯 Go、WAL）+ 嵌入式迁移器（`go:embed` 迁移文件、按 version 顺序、单事务/文件、仅前进式、失败回滚并保留 .bak）+ `settings` 键值表 + `SettingsService`（内存快照 + 变更写库 + 类型化访问）。数据目录经平台约定位置（mygo appfile 或 `os.UserConfigDir()/LibTV`）。

## Acceptance criteria

- [ ] 迁移器幂等：重复启动不重复执行；迁移失败回滚事务并报 E-DB-010
- [ ] settings 读写单测（内存 SQLite）：Get/Set/类型化访问/默认值
- [ ] DB 打不开时只读降级不崩溃
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过，改动代码覆盖 ≥ 80%

## Blocked by

- #001

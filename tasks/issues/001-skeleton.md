# 001 项目骨架：DDD 四层 + 组合根 + 空窗口

> 来源：PRD US-001 ｜ SPEC §2.2, §2.4 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：组合根 `cmd/libtv/main.go`

## What to build

建立 DDD 四层项目骨架（interfaces/application/domain/infrastructure + cmd/libtv 组合根），接入 mygo 依赖并跑通一个最小主窗口。依赖方向单向：interfaces → application → domain，infrastructure 实现 domain 接口，domain 零外部依赖。

## Acceptance criteria

- [ ] 目录结构与 SPEC §2.4 一致，`domain` 包不 import 其他层（import 检查可执行）
- [ ] `go run ./cmd/libtv` 启动出一个最小 MyGo 窗口
- [ ] `go build ./...`、`go vet ./...` 通过

## Blocked by

None - can start immediately.

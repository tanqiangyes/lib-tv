# 039 Result 页与长任务进度/取消

> 来源：PRD US-023(部分) ｜ SPEC §6.1 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：Result 页组件、进度/取消统一封装

## What to build

致命错误 Result 页（lobe-mygo `Result`）：E-DB-010（数据库损坏 → 恢复引导）、E-ENGINE-010（libmpv 加载失败 → 动态库路径说明）；长任务统一进度/取消组件（扫描 #017、导入 #028 复用）：进度条、计数、取消按钮、完成/部分失败汇总。

## Acceptance criteria

- [ ] Result 页人工验证（模拟 DB 打不开/缺 dll 场景），恢复引导可用
- [ ] 扫描/导入进度与取消统一体验（复用验证）
- [ ] `go build ./...`、`go vet ./...` 通过

## Blocked by

- #007

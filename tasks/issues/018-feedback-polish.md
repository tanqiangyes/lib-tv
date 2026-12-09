# 018 统一反馈收尾

> 来源：PRD US-023，FR-27 ｜ SPEC §4.3, §6 ｜ 阶段 P8 ｜ **类型：AFK**
> 涉及表：无 ｜ 涉及接口：全局 Toast 总线（viewmodel）、`AppError` → MsgKey 映射

## What to build

全应用统一反馈体验：全局 Toast 总线（所有 `AppError` 按 `MsgKey` 四语言翻译并插值展示，操作成功反馈统一风格）+ Result 页（E-DB-010 数据库损坏恢复引导、E-ENGINE-010 引擎加载失败）+ 长任务统一进度/取消组件（扫描/导入复用）+ 错误双轨日志（用户本地化文案 + 内部 Code/Cause 含上下文，禁止静默吞错）。收尾清点：核对 SPEC §6.1 错误分类全部有四语言文案键、全部任务票验收项关闭。

## Acceptance criteria

- [ ] 三类场景人工验证提示友好：断网播网络流 / 导入损坏 m3u / 删除播放中的文件
- [ ] 错误映射单测：全部 AppError Code → MsgKey → 四语言键存在（check_i18n 通过）
- [ ] Result 页恢复引导可用
- [ ] 全票清点：001~017 验收项全部勾选，PRD FR-1~30 逐条核对无缺失（对齐《开发任务.md》阶段 3 核对表）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #001 ~ #017（全部前置票）

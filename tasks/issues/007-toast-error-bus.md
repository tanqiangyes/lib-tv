# 007 全局 Toast 错误总线：AppError → 四语言文案

> 来源：PRD US-023(部分)，FR-27 ｜ SPEC §4.3, §6.1 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：`AppError`（domain）、viewmodel Toast 总线

## What to build

统一错误契约与反馈总线：domain 层定义 `AppError{Code, Cause, MsgKey, Params, Retryable}`；viewmodel 层全局 Toast 总线，任何服务返回 `*AppError` 自动按 `MsgKey` 四语言翻译并插值展示（lobe-mygo `Toast`）；错误双轨记录（用户本地化文案 + 内部 Code/Cause 日志，禁止静默吞错）。SPEC §6.1 全部错误码注册 MsgKey 并入四语言包。

## Acceptance criteria

- [ ] 全部 AppError Code → MsgKey → 四语言键存在（check_i18n 通过）
- [ ] 错误映射单测（Code→MsgKey 全覆盖）
- [ ] 人工验证：触发一个示例错误显示本地化 Toast，日志含 Code+Cause
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #004

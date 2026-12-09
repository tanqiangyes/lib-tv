# 001 应用骨架与主框架

> 来源：PRD US-001 / US-002 / US-004 ｜ SPEC §2.2, §2.4 ｜ 阶段 P0 ｜ **类型：HITL**（主框架视觉基调需用户确认后关闭）
> 涉及表：无 ｜ 涉及接口：组合根（cmd/libtv/main.go）、viewmodel 信号桥雏形

## What to build

建立 DDD 四层项目骨架并跑通最小可演示应用：`cmd/libtv` 组合根 + MyGo 主窗口（≥1120×720）+ lobe-mygo `SideNav`/`Header` 主框架 + 8 个导航项的空壳页（媒体库/网络直播/播放列表/最近播放/插件/设置，页面切换带 motion 过渡动效）+ 全局 `theme.Apply`（Lobe tokens、accent 渐变、明暗双主题跟随系统）。

依赖方向必须符合 SPEC：interfaces → application → domain，infrastructure 实现 domain 接口，domain 零外部依赖。

## Acceptance criteria

- [ ] 目录结构与 SPEC §2.4 一致；`domain` 包不 import interfaces/application/infrastructure（可用 `go list -deps` 或 import 检查验证）
- [ ] `go run ./cmd/libtv` 启动主窗口，侧边导航折叠/展开正常，空壳页可切换且带过渡动效
- [ ] 全局样式经 `theme.TokensOf(c)` 读取，无散落硬编码色值
- [ ] 跟随系统明暗外观切换，明/暗两套人工验证无对比度异常
- [ ] 窗口最小尺寸 ≥ 1120×720，标题为 i18n key
- [ ] `go build ./...`、`go vet ./...` 通过
- [ ] **HITL**：用户确认主框架视觉基调（明色/暗色截图评审）后关闭

## Blocked by

None - can start immediately.

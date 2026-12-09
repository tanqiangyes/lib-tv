# 008 mpv 视频 surface spike

> 来源：SPEC §11.1 / §10.2 头号风险 ｜ **类型：HITL**（结论需人工评审并回填 SPEC） ｜ 涉及表：无 ｜ 涉及接口：`VideoSurface` 抽象验证

## What to build

临时验证页验证 go-mpv 能否在 MyGo 窗口内呈现视频，依次验证：① purego（`nocgo` 标签）动态加载 libmpv-2.dll 可用性（事件/属性完整性）；② 经 MyGo `ffi`/`native` 获取窗口句柄 + mpv `wid` 子窗口嵌入；③ 兜底 A：独立无边框视频窗口分层叠放；④ 兜底 B：go-mpv render API 自绘。产出结论回填 SPEC §2.2，确定 `VideoSurface` 正式实现路径。

## Acceptance criteria

- [ ] 样例 mp4 在应用窗口内播放成功（任一路径），或记录全部不可行路径与最终选定方案
- [ ] purego 模式能力结论明确（可用 / 缺口清单 → 切 cgo 模式决策）
- [ ] 结论与最终方案回填 SPEC（独立 commit 说明）
- [ ] **HITL**：用户评审 spike 演示/结论后关闭

## Blocked by

- #002

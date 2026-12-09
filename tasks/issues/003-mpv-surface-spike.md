# 003 mpv 视频 surface spike

> 来源：SPEC §11.1 / §10.2 头号风险 ｜ 阶段 P0 ｜ **类型：HITL**（结论需人工评审并回填 SPEC）
> 涉及表：无 ｜ 涉及接口：`VideoSurface`（验证其抽象是否成立）

## What to build

用临时验证页（不进正式 UI 流程）验证 go-mpv 能否在 LibTV 的 MyGo 窗口内呈现视频画面，并确定正式路径。依次验证：

1. **purego（`nocgo` 构建标签）加载 libmpv-2.dll** 是否可用（事件回调、属性设置完整性）
2. **wid 子窗口路径**：经 MyGo `ffi`/`native` 能力获取窗口句柄，mpv `wid` 嵌入子窗口
3. **兜底路径 A**：独立无边框视频窗口分层叠放于主窗口内容区
4. **兜底路径 B**：go-mpv render API + 自绘

产出：结论回填 SPEC §2.2（确定 P2 的 `VideoSurface` 实现），保留最小 spike 代码或标记删除。

## Acceptance criteria

- [ ] 样例 mp4（testdata）在应用窗口内播放成功（任一路径），或记录全部不可行路径与选定方案
- [ ] purego 模式能力结论明确（可用 / 缺口清单 → 切 cgo 模式的决策）
- [ ] 结论与最终方案已回填 SPEC（单独 commit 说明）
- [ ] **HITL**：用户评审 spike 演示/结论后关闭

## Blocked by

- #001（主窗口存在）

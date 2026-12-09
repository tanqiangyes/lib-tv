# 002 主框架：SideNav 导航 + Header + 页面路由

> 来源：PRD US-004 ｜ SPEC §2.2, §6 ｜ **类型：HITL**（主框架视觉基调需用户确认后关闭） ｜ 涉及表：无 ｜ 涉及接口：`interfaces/app` 路由

## What to build

lobe-mygo `SideNav`（可折叠）+ `Header` + 内容区主框架；8 个导航项（媒体库/网络直播/播放列表/最近播放/插件/设置，播放页为隐藏路由）挂空壳页；页面切换带 motion 过渡动效；窗口 ≥ 1120×720。所有导航文案走 i18n key。

## Acceptance criteria

- [ ] 导航切换正常，折叠/展开交互顺畅，动效不卡顿
- [ ] 8 个导航项文案全部为 i18n key（无硬编码）
- [ ] 明暗两套主题下人工检查无对比度异常、无破样式
- [ ] `go build ./...`、`go vet ./...` 通过
- [ ] **HITL**：用户确认主框架视觉基调后关闭

## Blocked by

- #001

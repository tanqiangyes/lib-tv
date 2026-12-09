# 032 播放列表页 UI

> 来源：PRD US-016(UI 部分) ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：`PlaylistService` UI 绑定

## What to build

播放列表页：列表卡片墙（名称/条目数）+ 创建/重命名（Modal 输入）/删除（确认 Modal）+ 列表详情条目管理（`SortableList` 拖拽排序、移除条目）+ 媒体库右键/详情"加入播放列表"入口（多选目标列表）+ 空列表 Empty 引导"去媒体库添加"。

## Acceptance criteria

- [ ] 人工验证：创建/重命名/删除、拖拽排序重启保持、从媒体库加入
- [ ] 删除确认 Modal；名称校验错误红色提示
- [ ] 空列表引导点击跳转媒体库
- [ ] `go build ./...`、`go vet ./...` 通过

## Blocked by

- #031、#019

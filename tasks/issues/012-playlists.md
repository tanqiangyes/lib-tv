# 012 播放列表

> 来源：PRD US-016，FR-19 ｜ SPEC §3.1 ｜ 阶段 P6 ｜ **类型：AFK**
> 涉及表：`playlists`、`playlist_items` ｜ 涉及接口：`PlaylistService` 全方法

## What to build

播放列表全流程：创建/重命名/删除（删除确认 Modal）+ 媒体库右键/详情"加入播放列表"（同一媒体可属多列表）+ 列表内移除条目 + lobe-mygo `SortableList` 拖拽排序（position 持久化）+ 从播放列表点击条目按列表顺序播放 + 空列表 Empty 引导"去媒体库添加"。

## Acceptance criteria

- [ ] 增删改/重排序逻辑单测：名称唯一约束（E 错误）、position 重排、级联删除
- [ ] 播放列表名校验：非空、≤100 字符、去首尾空白
- [ ] 人工验证：拖拽排序重启保持、按列表顺序连播
- [ ] 空列表显示引导，点击跳转媒体库
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过
- [ ] migration 与业务代码同一 commit

## Blocked by

- #006（媒体条目存在）

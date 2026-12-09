# 031 播放列表服务与存储

> 来源：PRD US-016(服务部分)，FR-19 ｜ **类型：AFK** ｜ 涉及表：`playlists`、`playlist_items` ｜ 涉及接口：`PlaylistService` 全方法

## What to build

播放列表领域服务：创建/重命名/删除（名称校验：非空、去首尾空白 ≤100 字符、唯一）+ 条目加入（同一媒体可属多列表）/移除 + `Reorder` position 重排持久化 + 按列表顺序播放入口。

## Acceptance criteria

- [ ] 服务单测：CRUD、名称校验（空/超长/重复）、重排、级联删除
- [ ] 从列表点击按顺序连播编排（fake engine 单测）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过
- [ ] migration 与业务代码同一 commit

## Blocked by

- #005

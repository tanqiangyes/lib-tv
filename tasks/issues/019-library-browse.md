# 019 媒体库浏览页：封面墙/列表/搜索/排序 + 点播打通

> 来源：PRD US-006，FR-6/7 ｜ SPEC §8 ｜ **类型：AFK** ｜ 涉及表：读 `media_items` ｜ 涉及接口：`LibraryService.Search`、`PlaybackService.Play`

## What to build

媒体库页端到端打通：封面墙（`Grid`+封面卡：封面/标题/时长或艺术家角标）与列表视图（`Segmented` 切换，列：标题/类型/时长/艺术家/大小/添加时间）+ 关键字搜索（`SearchBar`，标题/艺术家/专辑模糊）+ 类型筛选（视频/音频/全部）+ 排序（标题/时长/添加时间升降序）+ 分页或虚拟化（1 万条滚动 ≥60fps）+ Skeleton 加载态 + Empty 空态引导"添加目录" + **点击条目即播放**。

## Acceptance criteria

- [ ] 端到端人工验证：添加目录 → 扫出 → 封面墙浏览 → 点击播放
- [ ] 搜索/筛选/排序组合查询单测（SQL 层）
- [ ] 1 万条目滚动流畅（分页 200/页或虚拟化）
- [ ] 空库显示 Empty 引导；扫描中显示 Skeleton
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #013、#017、#018

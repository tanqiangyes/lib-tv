# 006 媒体库扫描与浏览闭环

> 来源：PRD US-005 / US-006，FR-5/6/7 ｜ SPEC §5.1, §8 ｜ 阶段 P3 ｜ **类型：AFK**
> 涉及表：`library_folders`、`media_items`（含索引） ｜ 涉及接口：`LibraryService`、`ScanJob`、`MediaScanner`（domain 端口）

## What to build

端到端闭环"添加目录 → 扫描入库 → 浏览 → 点击播放"：设置页目录管理（视频/音乐库分开，增删）+ 后台扫描（增量 diff：指纹 path+size+mtime；跳过符号链接与隐藏目录；每 500 条一事务；ScanEvent 进度/错误不中断）+ 媒体库页（封面墙 `Grid`/列表 `Segmented` 切换、类型筛选 视频/音频/全部、关键字搜索、排序 标题/时长/添加时间、分页或虚拟化、Skeleton/Empty）+ 点击条目调用 PlaybackService 播放。

## Acceptance criteria

- [ ] 端到端人工验证：添加目录 → 扫出媒体 → 封面墙浏览 → 点击播放成功
- [ ] 增量扫描单测：新增/修改（重建封面位）/删除（级联清理）/重复目录幂等/非法目录 E-SCAN-010
- [ ] 扫描异步不阻塞 UI，显示进度与取消入口；单文件失败不影响整轮
- [ ] 1 万条目滚动流畅（虚拟化列表或分页 200/页）
- [ ] 重启后媒体库数据保持
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过，改动代码覆盖 ≥ 80%
- [ ] migration 与业务代码同一 commit

## Blocked by

- #002（存储/设置）、#004（播放）

# 017 扫描引擎：目录管理 + 增量 diff

> 来源：PRD US-005，FR-5 ｜ SPEC §5.1 ｜ **类型：AFK** ｜ 涉及表：`library_folders`、`media_items` ｜ 涉及接口：`LibraryService.AddFolder/RemoveFolder`、`ScanJob`、`MediaScanner` 端口

## What to build

本地扫描：设置页目录管理（视频/音乐库分开增删）+ 后台异步扫描（扩展名白名单识别、指纹 path+size+mtime、跳过符号链接与隐藏目录、增量 INSERT/UPDATE/DELETE、每 500 条一事务）+ `ScanEvent` 进度/计数/错误事件（单文件失败不中断整轮）。封面位在 UPDATE 时置空待重建。

## Acceptance criteria

- [ ] 增量扫描单测：新增/修改/删除（级联清理引用）/重复目录幂等/非法目录 E-SCAN-010
- [ ] 扫描异步不阻塞 UI，进度可见、可取消
- [ ] 重启后目录与媒体数据保持
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过，覆盖 ≥ 80%
- [ ] migration 与业务代码同一 commit

## Blocked by

- #005

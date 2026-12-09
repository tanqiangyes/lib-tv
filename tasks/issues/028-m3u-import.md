# 028 m3u 解析与导入

> 来源：PRD US-015(导入部分)，FR-4 ｜ SPEC §5.2 ｜ **类型：AFK** ｜ 涉及表：`channel_groups`、`channels` ｜ 涉及接口：`IPTVService.Import`、m3u 解析器

## What to build

m3u/m3u8 导入（本地文件 + 远程订阅 URL）：解析 `#EXTINF` 属性（tvg-name/tvg-logo/group-title）、`group-title` 建组、同组同名同 URL 去重、多源同频道 → 首地址主源 + `alt_urls`、文件 ≤10MB、畸形行跳过并告警；后台导入 + 进度 + 取消。

## Acceptance criteria

- [ ] 解析单测：标准文件、EXTINF 全属性、无 #EXTM3U 宽容、畸形行跳过、去重、超 10MB 拒绝
- [ ] 导入后台执行不阻塞 UI，进度可见可取消
- [ ] 导入统计（新增/去重跳过/告警行数）正确
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过
- [ ] migration 与业务代码同一 commit

## Blocked by

- #005

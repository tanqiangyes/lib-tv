# 014 IPTV 直播源

> 来源：PRD US-015，FR-4 ｜ SPEC §5.2, §5.4 ｜ 阶段 P5 ｜ **类型：AFK**
> 涉及表：`channel_groups`、`channels`（alt_urls JSON、is_favorite、source_id） ｜ 涉及接口：`IPTVService`、`infrastructure/iptv/m3u` 解析器

## What to build

m3u/m3u8 导入（本地文件 + 远程订阅 URL；解析 `#EXTINF` 属性 tvg-name/tvg-logo/group-title；`group-title` 建组；同组同名同 URL 去重；多源同频道 → 首地址主源 + `alt_urls`；文件 ≤10MB；畸形行跳过并告警）+ 直播页（左侧分组列表 + 右侧频道卡网格：logo/名称；分组筛选 + 频道搜索）+ 点击频道即播 + 方向键上一/下一频道 + 收藏 + 频道不可达（E-IPTV-010）提示"换源"（多源频道轮换）+ 导入进度与取消。

## Acceptance criteria

- [ ] m3u 解析单测：标准文件、EXTINF 全属性、无 #EXTM3U 宽容、畸形行跳过、去重、超 10MB 拒绝
- [ ] 人工验证：导入真实 IPTV 列表 → 分组浏览 → 换台（方向键）→ 收藏
- [ ] 不可达频道：错误提示 + 换源按钮轮换 alt_urls
- [ ] 导入后台执行不阻塞 UI，可取消
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过
- [ ] migration 与业务代码同一 commit

## Blocked by

- #013（网络流播放能力）

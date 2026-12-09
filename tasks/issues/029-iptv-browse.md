# 029 直播源浏览页：分组 + 频道卡 + 换台

> 来源：PRD US-015(浏览部分) ｜ SPEC §6 ｜ **类型：AFK** ｜ 涉及表：读 `channel_groups`/`channels` ｜ 涉及接口：`IPTVService.Groups/Channels`

## What to build

直播页：左侧分组列表（lobe-mygo 列表）+ 右侧频道卡网格（logo/名称，无 logo 占位渐变）+ 分组筛选与频道名搜索 + 点击频道即播 + 方向键上一/下一频道 + 缓冲态与错误反馈。

## Acceptance criteria

- [ ] 人工验证：导入真实 IPTV 列表 → 分组浏览 → 点击播放 → 方向键换台
- [ ] 分组筛选与搜索组合正确
- [ ] 频道播放走网络流管线（复用 #027 缓冲/错误处理）
- [ ] `go build ./...`、`go vet ./...` 通过

## Blocked by

- #027、#028

# 030 频道收藏与换源

> 来源：PRD US-015(增强) ｜ SPEC §5.4 ｜ **类型：AFK** ｜ 涉及表：`channels`（is_favorite、alt_urls） ｜ 涉及接口：`IPTVService.ToggleFavorite/Sources`

## What to build

频道收藏（星标切换，收藏分组置顶显示）+ 换源：同一频道多地址（alt_urls）播放失败（E-IPTV-010）时提示"换源"，轮换备用地址重试。

## Acceptance criteria

- [ ] 收藏切换即时生效、重启保持；收藏组置顶（单测）
- [ ] 换源轮换逻辑单测（主源失败 → 依次 alt_urls → 全失败报错）
- [ ] 人工验证：不可达频道换源提示与轮换
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #029

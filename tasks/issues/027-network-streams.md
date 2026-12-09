# 027 网络流播放：URL 校验 + HLS + 超时重试

> 来源：PRD US-014，FR-3 ｜ SPEC §5.2, §5.3 ｜ **类型：AFK** ｜ 涉及表：`media_items`（kind='stream'，folder_id NULL） ｜ 涉及接口：URL 校验、`PlaybackService` 网络源

## What to build

"打开网络流"入口：URL 输入表单（scheme ∈ http/https、长度 ≤2048，非法输入红色提示不触发播放）+ http/https 直链与 HLS（m3u8）播放 + 缓冲状态 `Spin`/`Progress` + Loading 超时 30s 自动重试 1 次（间隔 2s）→ 失败本地化错误 Toast + 手动重试按钮；网络流可加入播放列表与历史。

## Acceptance criteria

- [ ] URL 校验单测：scheme 白名单、file:// 与 data:// 拒绝、超长拒绝
- [ ] 人工验证：m3u8 与 mp4 直链播放、缓冲态显示
- [ ] 断网场景：超时 → 自动重试 1 次 → 友好错误 + 手动重试可用
- [ ] 网络流入历史/列表正常（folder_id NULL 路径）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #010

# 018 封面与元数据：ffprobe/tag 解析 + 缓存 + 降级

> 来源：PRD US-007(部分)，FR-8 ｜ SPEC §1.2-D5/D6, §6.2 ｜ **类型：AFK** ｜ 涉及表：`media_items` 元数据列、`cover_path` ｜ 涉及接口：metadata reader 端口、封面 LRU 缓存

## What to build

扫描后异步补全：bundled `ffprobe` 探测技术信息（编码/分辨率/码率/采样率，4 worker 并发）+ `ffmpeg` 截帧生成视频缩略图（10% 处）+ `dhowden/tag` 读音频标签与内嵌封面 + 封面缓存目录（LRU 上限 ≈50MB）+ 无封面按标题 hash 选渐变占位。**无 ffprobe/ffmpeg 时降级**：仅扩展名 + tag 基础信息、无缩略图，日志说明。

## Acceptance criteria

- [ ] ffprobe JSON 解析单测（固定样例）；tag 解析单测（含损坏文件容错）
- [ ] 视频缩略图/音频内嵌封面缓存落盘并可复用（二次扫描不重复生成）
- [ ] 无 ffprobe 环境：降级路径可用且显式说明
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #017

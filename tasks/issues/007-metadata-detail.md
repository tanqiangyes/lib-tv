# 007 详情与元数据

> 来源：PRD US-007，FR-8 ｜ SPEC §1.2-D5/D6, §6.2 ｜ 阶段 P3 ｜ **类型：AFK**
> 涉及表：`media_items`（元数据列更新、`cover_path`） ｜ 涉及接口：`LibraryService.Detail/UpdateTags`、metadata reader（domain 端口）

## What to build

扫描期元数据补全：bundled `ffprobe` 探测视频/音频技术信息（编码/分辨率/码率/采样率）+ `dhowden/tag` 读取音频标签与内嵌封面 + 封面缓存目录（LRU 上限）+ 视频/音频无封面时按标题 hash 选 lobe 渐变占位 + 详情 Drawer（lobe-mygo）展示全部技术信息 + 标签编辑（标题/艺术家/专辑）保存并即时刷新列表。**无 ffprobe 时能力降级**：隐藏技术信息、仅用 tag/扩展名基础信息。

## Acceptance criteria

- [ ] 视频详情显示时长/分辨率/编码/码率；音频详情显示时长/采样率/标签
- [ ] 编辑标题/艺术家/专辑保存后列表即时刷新，重启保持
- [ ] 损坏文件元数据读取失败显式处理（E-SCAN 类错误，不崩溃）
- [ ] 无 ffprobe 环境：详情降级展示 + 设置/日志说明，应用可用
- [ ] tag 解析单测（含损坏文件容错）；ffprobe 输出解析单测（用固定 JSON 样例）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #006（媒体条目存在）

# 020 详情 Drawer：技术信息 + 标签编辑

> 来源：PRD US-007，FR-8 ｜ **类型：AFK** ｜ 涉及表：`media_items`（标签列） ｜ 涉及接口：`LibraryService.Detail/UpdateTags`

## What to build

点击媒体打开详情 `Drawer`（lobe-mygo）：封面、标题、时长、分辨率、视频/音频编码、码率、采样率、文件路径（按 kind 显示对应字段）+ 标签编辑（标题/艺术家/专辑）保存后列表即时刷新；元数据缺失字段显示"—"，损坏文件显式错误提示。

## Acceptance criteria

- [ ] 视频显示分辨率/编码/码率；音频显示采样率/标签（人工验证）
- [ ] 编辑保存后浏览页即时刷新，重启保持
- [ ] 降级环境（无 ffprobe）技术信息显示"—"不报错
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #019

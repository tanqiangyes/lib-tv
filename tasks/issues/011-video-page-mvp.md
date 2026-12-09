# 011 视频播放页 MVP：画面嵌入 + 基础控制

> 来源：PRD US-008(核心)，FR-9/12 ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：`PlaybackService` 雏形、VideoSurface

## What to build

视频播放页第一版（沉浸式布局、画面铺满内容区、封面渐变氛围背景）：播放/暂停（含中央图标过渡动效）、进度条拖拽 seek、当前时间/总时长、音量滑杆 + 静音、10s 快进/快退（按钮 + 方向键）。经 #010 适配器真实出画面。

## Acceptance criteria

- [ ] 本地 mp4/mkv 播放/暂停/拖拽 seek/音量/静音人工验证
- [ ] 快进快退 ±10s 正确（边界截断到 [0, duration]）
- [ ] 人工验证画面嵌入方案（对应 spike 结论）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过

## Blocked by

- #006、#010

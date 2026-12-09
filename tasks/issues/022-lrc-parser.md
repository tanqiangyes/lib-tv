# 022 lrc 歌词解析器

> 来源：PRD US-012(解析部分) ｜ **类型：AFK** ｜ 涉及表：无 ｜ 涉及接口：`infrastructure/lyrics` 纯函数

## What to build

.lrc 解析纯函数库：行格式 `[mm:ss.xx]`（毫秒 2~3 位兼容）+ 多时间戳行 + `[offset:]` 全局偏移 + 元数据标签（ti/ar/al）+ 畸形时间戳容错跳过；输出有序行列表 + 二分查找当前行接口。

## Acceptance criteria

- [ ] 单测覆盖：多时间戳、offset 正负、畸形行跳过、乱序时间戳排序、空文件
- [ ] 二分查找边界单测（行首/行尾/间隙）
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` 通过，解析器覆盖 ≥ 80%

## Blocked by

- #001

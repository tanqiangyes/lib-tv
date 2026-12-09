// Package lyrics 定义歌词域模型：LyricsLine 和 Lyrics。
package lyrics

import "time"

// LyricsLine 一行歌词。
type LyricsLine struct {
	// Time 歌词时间点（毫秒）。
	Time time.Duration
	// Text 歌词文本。
	Text string
}

// Lyrics 歌词集合（按时间排序）。
type Lyrics struct {
	// Lines 歌词行（按时间排序）。
	Lines []LyricsLine
	// Meta 元数据标签（ti/ar/al/offset）。
	Meta map[string]string
}

// Find 二分查找指定时间点的歌词行索引。
// 返回最大的索引 i 使得 Lines[i].Time <= t；如果 t 超出范围则返回 -1。
func (l *Lyrics) Find(t time.Duration) int {
	if len(l.Lines) == 0 {
		return -1
	}

	// 边界检查：t 小于第一个时间戳或大于最后一个时间戳
	if t < l.Lines[0].Time || t > l.Lines[len(l.Lines)-1].Time {
		return -1
	}

	// 二分查找：找到最大的 i 使得 Lines[i].Time <= t
	left, right := 0, len(l.Lines)-1
	for left <= right {
		mid := (left + right) / 2
		if l.Lines[mid].Time <= t {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	// right 是最后一个满足 Lines[right].Time <= t 的索引
	if right >= 0 && l.Lines[right].Time <= t {
		return right
	}
	return -1
}

// Line 获取指定索引的歌词行。
func (l *Lyrics) Line(idx int) *LyricsLine {
	if idx >= 0 && idx < len(l.Lines) {
		return &l.Lines[idx]
	}
	return nil
}

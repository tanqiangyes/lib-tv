package playback

import "github.com/tanqiangyes/lib-tv/internal/domain/media"

// Track 是播放队列条目：可播放源 + 展示信息（FR-19 队列面板/FR-6 封面墙复用）。
type Track struct {
	Source media.Source
	Title  string
}

// PlayMode 播放模式（FR-11：顺序/单曲循环/列表循环/随机）。
type PlayMode string

const (
	ModeSequential PlayMode = "sequential" // 顺序播放，队尾即停
	ModeLoopOne    PlayMode = "loop_one"   // 单曲循环
	ModeLoopAll    PlayMode = "loop_all"   // 列表循环
	ModeShuffle    PlayMode = "shuffle"    // 随机（洗牌队列，避免连续重复）
)

// ValidPlayMode 校验模式合法性。
func ValidPlayMode(m PlayMode) bool {
	switch m {
	case ModeSequential, ModeLoopOne, ModeLoopAll, ModeShuffle:
		return true
	}
	return false
}

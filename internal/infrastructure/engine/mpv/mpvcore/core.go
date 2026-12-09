// Package mpvcore 承载 mpv 适配器的纯逻辑（均衡器滤镜链、事件原因映射）。
//
// 独立于 go-mpv 依赖：无 libmpv 环境下也可完整单测（SPEC §9.1）。
package mpvcore

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
)

// EqualizerChain 将均衡器预设转换为 mpv af 属性值（lavfi equalizer 链，FR-17）。
// 形如：lavfi=[equalizer=f=31:t=q:w=1:g=4,equalizer=f=62:t=q:w=1:g=-2,...]
func EqualizerChain(p playback.EqualizerPreset) string {
	var b strings.Builder
	b.WriteString("lavfi=[")
	for i, g := range p.Bands {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "equalizer=f=%s:t=q:w=1:g=%s",
			strconv.FormatFloat(playback.EQFrequencies[i], 'f', -1, 64),
			strconv.FormatFloat(g, 'f', -1, 64))
	}
	b.WriteString("]")
	return b.String()
}

// MapEndReason 将 go-mpv EndFile 原因码映射为 domain 端态（SPEC §5.3）。
// 输入为 uint32（mpv.Reason 底层值），避免 mpvcore 依赖 go-mpv。
const (
	reasonEOF      uint32 = 0
	reasonStop     uint32 = 2
	reasonQuit     uint32 = 3
	reasonError    uint32 = 4
	reasonRedirect uint32 = 5
)

func MapEndReason(reason uint32) (playback.EndReason, bool) {
	switch reason {
	case reasonEOF:
		return playback.EndReasonEOF, true
	case reasonStop, reasonQuit:
		return playback.EndReasonStop, true
	case reasonError, reasonRedirect:
		return playback.EndReasonError, true
	default:
		return "", false
	}
}

// ValidVolume 校验音量域 [0, 100]（FR-12）。
func ValidVolume(pct int) bool { return pct >= 0 && pct <= 100 }

// FormatDurationSeconds 将时长格式化为 mpv 属性用的秒数字符串（负数夹为 0）。
func FormatDurationSeconds(d interface{ Seconds() float64 }) string {
	s := d.Seconds()
	if s < 0 {
		s = 0
	}
	return strconv.FormatFloat(s, 'f', 3, 64)
}

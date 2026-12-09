// Package subtitle 提供字幕样式映射器：将字幕样式映射为 mpv 属性。
package subtitle

import (
	"fmt"
	"strings"

	"github.com/tanqiangyes/lib-tv/internal/domain/settings"
)

// StyleMapper 字幕样式映射器。
type StyleMapper struct{}

// ToMpvProperties 将字幕样式映射为 mpv 属性。
// mpv 属性：
//   - sub-font-size: 字号（1-100，默认 55）
//   - sub-color: 颜色（#RRGGBB，如 "#FFFFFF"）
//   - sub-border-color: 描边颜色
//   - sub-border-size: 描边宽度（0-10，默认 3）
//   - sub-pos: 位置偏移（0-100，默认 100）
func (m *StyleMapper) ToMpvProperties(style settings.SubtitleStyle) map[string]string {
	props := make(map[string]string)

	// 字号
	if style.Size > 0 && style.Size <= 100 {
		props["sub-font-size"] = fmt.Sprintf("%d", style.Size)
	}

	// 颜色
	if style.Color != "" {
		props["sub-color"] = style.Color
	}

	// 描边颜色（简化：与主色相同）
	if style.Color != "" {
		props["sub-border-color"] = style.Color
	}

	// 描边宽度
	if style.Border >= 0 && style.Border <= 10 {
		props["sub-border-size"] = fmt.Sprintf("%d", style.Border)
	}

	// 位置偏移
	if style.Offset >= -100 && style.Offset <= 100 {
		props["sub-pos"] = fmt.Sprintf("%d", 100+style.Offset) // mpv 的 sub-pos 是 0-100，偏移是 -100 到 +100
	}

	return props
}

// ToString 将字幕样式序列化为字符串（用于持久化）。
func ToString(style settings.SubtitleStyle) string {
	return fmt.Sprintf("%d,%s,%d,%d", style.Size, style.Color, style.Border, style.Offset)
}

// FromString 从字符串解析字幕样式。
func FromString(s string) settings.SubtitleStyle {
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		return settings.DefaultSubtitleStyle()
	}

	style := settings.SubtitleStyle{}
	if size, err := parseInt(parts[0]); err == nil {
		style.Size = size
	}
	style.Color = parts[1]
	if border, err := parseInt(parts[2]); err == nil {
		style.Border = border
	}
	if offset, err := parseInt(parts[3]); err == nil {
		style.Offset = offset
	}

	return style
}

func parseInt(s string) (int, error) {
	var v int
	if _, err := fmt.Sscanf(s, "%d", &v); err != nil {
		return 0, err
	}
	return v, nil
}

package playeraudio

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/domain/lyrics"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// LyricsView 歌词显示组件。
type LyricsView struct {
	lyrics    *lyrics.Lyrics
	posSec    float64
	onSeek    func(time.Duration)
	selecting bool
}

// NewLyricsView 创建歌词显示组件。
func NewLyricsView(onSeek func(time.Duration)) *LyricsView {
	return &LyricsView{onSeek: onSeek}
}

// SetLyrics 设置歌词。
func (v *LyricsView) SetLyrics(l *lyrics.Lyrics) {
	v.lyrics = l
}

// SetPosition 设置当前播放位置（秒）。
func (v *LyricsView) SetPosition(posSec float64) {
	v.posSec = posSec
}

// View 渲染歌词组件。
func (v *LyricsView) View(c *ui.Context) {
	tk := theme.TokensOf(c)
	m := locales.In(c.Locale())

	if v.lyrics == nil || len(v.lyrics.Lines) == 0 {
		v.renderEmpty(c, m, tk)
		return
	}

	v.renderLyrics(c, m, tk)
}

// renderEmpty 渲染空态。
func (v *LyricsView) renderEmpty(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Center().Gap(16).Children(func() {
		display.Empty(c, display.EmptyProps{
			Icon:        lucide.Music(),
			Title:       m.LyricsEmpty(),
			Description: "",
		})
		if action.Button(c, m.LyricsSelect(), action.ButtonProps{Variant: action.Primary}).Clicked() {
			v.selectLyrics(c)
		}
	})
}

// renderLyrics 渲染歌词列表。
func (v *LyricsView) renderLyrics(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	// 找到当前行
	currentIdx := v.lyrics.Find(time.Duration(v.posSec * float64(time.Second)))

	ui.Column(c).Gap(8).Children(func() {
		// 手动选择按钮
		ui.Row(c).Gap(8).Children(func() {
			if action.Button(c, m.LyricsSelect(), action.ButtonProps{Size: theme.Small}).Clicked() {
				v.selectLyrics(c)
			}
		})

		// 歌词列表（滚动容器）
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			for i, line := range v.lyrics.Lines {
				v.renderLine(c, i, line, i == currentIdx, tk)
			}
		})
	})
}

// renderLine 渲染歌词行。
func (v *LyricsView) renderLine(c *ui.Context, idx int, line lyrics.LyricsLine, active bool, tk *theme.Tokens) {
	// 样式：当前行 accent 高亮 + 放大
	var fontSize float32 = 14
	var color ui.Color = tk.TextSecondary
	var fontWeight int = 400

	if active {
		fontSize = 18
		color = tk.Primary
		fontWeight = 600
	}

	row := ui.Row(c).Padding(8, 12).Radius(4).Gap(8).Children(func() {
		// 时间戳
		ui.Text(c, formatTime(line.Time)).FontSize(12).TextColor(tk.TextTertiary).Width(50)
		// 歌词文本
		ui.Text(c, line.Text).FontSize(fontSize).FontWeight(fontWeight).TextColor(color).Grow(1)
	})

	if active {
		row.Background(tk.FillTertiary)
	}

	// 点击跳转
	if row.Clicked() {
		if v.onSeek != nil {
			v.onSeek(line.Time)
		}
	}
}

// selectLyrics 手动选择歌词文件。
func (v *LyricsView) selectLyrics(c *ui.Context) {
	if v.selecting {
		return
	}
	v.selecting = true
	defer func() { v.selecting = false }()

	// TODO: 打开文件对话框选择 .lrc 文件
	// 当前简化：提示用户
}

// formatTime 格式化时间戳（mm:ss）。
func formatTime(d time.Duration) string {
	total := int(d.Seconds())
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

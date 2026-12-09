package playervideo

import (
	"context"
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// SubtitleMenu 字幕轨道菜单组件。
type SubtitleMenu struct {
	svc       *service.PlaybackService
	open      bool
	selecting bool
}

// NewSubtitleMenu 创建字幕菜单。
func NewSubtitleMenu(svc *service.PlaybackService) *SubtitleMenu {
	return &SubtitleMenu{svc: svc}
}

// View 渲染字幕菜单。
func (m *SubtitleMenu) View(c *ui.Context) {
	loc := locales.In(c.Locale())

	// 字幕按钮
	subtitles := m.svc.Subtitles()
	if len(subtitles) == 0 {
		// 无字幕：显示"无字幕"按钮（不可用）
		if action.Button(c, loc.SubtitleNone(), action.ButtonProps{Variant: action.Text}).Clicked() {
			// 无操作
		}
		return
	}

	// 字幕轨道菜单
	items := []overlay.MenuItem{
		{Key: "off", Label: loc.SubtitleOff()},
	}
	for _, sub := range subtitles {
		name := filepath.Base(sub)
		items = append(items, overlay.MenuItem{
			Key:   filepath.Join(sub),
			Label: name,
		})
	}
	items = append(items, overlay.MenuItem{
		Key:   "select",
		Label: loc.SubtitleSelect(),
	})

	chosen := overlay.DropdownMenu(c, &m.open, overlay.DropdownMenuProps{Items: items}, func(b ui.Element) {
		action.StyleActionIcon(c, b, lucide.Subtitles(), action.ActionIconProps{
			Size: theme.Small, Title: loc.SubtitleMenu(),
		})
	})
	if chosen == "off" {
		m.clear()
	} else if chosen == "select" {
		m.selectFile(c)
	} else if chosen != "" {
		m.selectSubtitle(chosen)
	}
}

// clear 清除字幕。
func (m *SubtitleMenu) clear() {
	_ = m.svc.ClearSubtitles()
}

// select 手动选择字幕文件。
func (m *SubtitleMenu) selectFile(c *ui.Context) {
	if m.selecting {
		return
	}
	m.selecting = true
	defer func() { m.selecting = false }()

	// TODO: 打开文件对话框选择字幕文件
	// 当前简化：提示用户
}

// selectSubtitle 选择字幕轨道。
func (m *SubtitleMenu) selectSubtitle(path string) {
	_ = m.svc.AddSubtitle(context.Background(), path, true)
}

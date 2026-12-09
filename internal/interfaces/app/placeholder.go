package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// placeholderView 渲染占位页：居中 Empty 空态（图标 + 标题 + 提示）。
// 各功能票（#017/#019/#028 等）会用真实页面替换对应路由的 view。
func placeholderView(c *ui.Context, key string) {
	tk := theme.TokensOf(c)
	m := tr(c)

	var title, hint string
	switch key {
	case routeLibrary:
		title, hint = m.LibraryEmptyTitle, m.LibraryEmptyHint
	case routeIPTV:
		title, hint = m.IPTVEmptyTitle, m.IPTVEmptyHint
	case routePlaylist:
		title, hint = m.PlaylistEmptyTitle, m.PlaylistEmptyHint
	case routeHistory:
		title, hint = m.HistoryEmptyTitle, m.HistoryEmptyHint
	case routePlugins:
		title, hint = m.PluginsEmptyTitle, m.PluginsEmptyHint
	case routeSettings:
		title, hint = m.SettingsTitle, m.SettingsTitle
	case routePlayerVideo:
		title, hint = m.PlayerVideoEmptyTitle, m.PlayerVideoEmptyHint
	case routePlayerAudio:
		title, hint = m.PlayerAudioEmptyTitle, m.PlayerAudioEmptyHint
	default:
		title, hint = m.LibraryEmptyTitle, m.LibraryEmptyHint
	}

	ui.Column(c).Fill().Center().TextColor(tk.TextSecondary).Children(func() {
		display.Empty(c, display.EmptyProps{Icon: routes[key].icon(), Title: title, Description: hint})
	})
}

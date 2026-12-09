package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

// placeholderView 渲染占位页：居中 Empty 空态（图标 + 标题 + 提示）。
// 各功能票（#035/#037/#046 等）会用真实页面替换对应路由的 view。
func placeholderView(c *ui.Context, key string) {
	m := tr(c)

	var title, hint string
	switch key {
	case routeLibrary:
		title, hint = m.EmptyLibraryTitle(), m.EmptyLibraryHint()
	case routeIPTV:
		title, hint = m.EmptyIPTVTitle(), m.EmptyIPTVHint()
	case routePlaylist:
		title, hint = m.EmptyPlaylistTitle(), m.EmptyPlaylistHint()
	case routeHistory:
		title, hint = m.EmptyHistoryTitle(), m.EmptyHistoryHint()
	case routePlugins:
		title, hint = m.EmptyPluginsTitle(), m.EmptyPluginsHint()
	case routeSettings:
		title, hint = m.EmptySettingsTitle(), m.EmptySettingsHint()
	case routePlayerVideo:
		title, hint = m.EmptyPlayerVideoTitle(), m.EmptyPlayerVideoHint()
	case routePlayerAudio:
		title, hint = m.EmptyPlayerAudioTitle(), m.EmptyPlayerAudioHint()
	default:
		title, hint = m.EmptyLibraryTitle(), m.EmptyLibraryHint()
	}

	ui.Column(c).Fill().Center().Children(func() {
		display.Empty(c, display.EmptyProps{Icon: routes[key].icon(), Title: title, Description: hint})
	})
}

package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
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
	default:
		title, hint = m.EmptyLibraryTitle(), m.EmptyLibraryHint()
	}

	ui.Column(c).Fill().Center().Gap(24).Children(func() {
		display.Empty(c, display.EmptyProps{Icon: routes[key].icon(), Title: title, Description: hint})
		// 媒体库空态的临时播放入口（#037 媒体库落地后由条目点击替代）
		if key == routeLibrary && videoPage != nil {
			if action.Button(c, m.PlayerOpenFile(), action.ButtonProps{Variant: action.Primary}).Clicked() {
				state.navigate(routePlayerVideo)
				videoPage.OpenFile()
			}
		}
	})
}

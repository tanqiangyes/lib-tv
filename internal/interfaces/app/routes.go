package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// 路由常量。播放页为隐藏路由：不在侧栏出现，由媒体库点击等入口触发。
const (
	routeLibrary     = "library"
	routeIPTV        = "iptv"
	routePlaylist    = "playlist"
	routeHistory     = "history"
	routePlugins     = "plugins"
	routeSettings    = "settings"
	routePlayerVideo = "player-video"
	routePlayerAudio = "player-audio"
)

// navRoutes 是侧栏展示顺序。
var navRoutes = []string{routeLibrary, routePlayerAudio, routeIPTV, routePlaylist, routeHistory, routePlugins, routeSettings}

// text 便于路由标题从 catalog 取词（跟随应用语言即时切换）。
type text func(m locales.Messages) string

type route struct {
	title text
	icon  func() *ui.SVG
	view  func(c *ui.Context)
}

func tr(c *ui.Context) locales.Messages { return locales.In(c.Locale()) }

var routes = map[string]route{
	routeLibrary: {
		title: func(m locales.Messages) string { return m.NavLibrary() }, icon: lucide.Clapperboard,
		view: func(c *ui.Context) { libraryPage.View(c) },
	},
	routeIPTV: {
		title: func(m locales.Messages) string { return m.NavIPTV() }, icon: lucide.Tv,
		view: func(c *ui.Context) { browsePage.View(c) },
	},
	routePlaylist: {
		title: func(m locales.Messages) string { return m.NavPlaylist() }, icon: lucide.ListMusic,
		view: func(c *ui.Context) { playlistPage.View(c) },
	},
	routeHistory: {
		title: func(m locales.Messages) string { return m.NavHistory() }, icon: lucide.History,
		view: func(c *ui.Context) { historyPage.View(c) },
	},
	routePlugins: {
		title: func(m locales.Messages) string { return m.NavPlugins() }, icon: lucide.Puzzle,
		view: func(c *ui.Context) { pluginsPage.View(c) },
	},
	routeSettings: {
		title: func(m locales.Messages) string { return m.NavSettings() }, icon: lucide.Settings,
		view: func(c *ui.Context) { settingsPage.View(c) },
	},
	routePlayerVideo: {
		title: func(m locales.Messages) string { return m.PlayerVideoTitle() }, icon: lucide.Film,
		view: func(c *ui.Context) { videoPage.View(c) },
	},
	routePlayerAudio: {
		title: func(m locales.Messages) string { return m.PlayerAudioTitle() }, icon: lucide.ListMusic,
		view: func(c *ui.Context) { audioPage.View(c) },
	},
}

func routeOf(key string) route {
	r, ok := routes[key]
	if !ok {
		return routeOf(routeLibrary)
	}
	if r.view == nil {
		r.view = func(c *ui.Context) { placeholderView(c, key) }
	}
	return r
}

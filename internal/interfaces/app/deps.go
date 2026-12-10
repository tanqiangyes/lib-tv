package app

import (
	"github.com/egoist/mygo"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/plugin"
	"github.com/tanqiangyes/lib-tv/internal/infrastructure/iptv/m3u"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/view/history"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/view/iptv"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/view/library"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/view/playeraudio"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/view/playervideo"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/view/playlist"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/view/plugins"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/view/settings"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/viewmodel"
)

// Deps 组合根注入的依赖（interfaces → application，方向合规）。
type Deps struct {
	Settings *service.SettingsService
	Playback *service.PlaybackService
	Library  *service.LibraryService
}

var (
	deps         Deps
	settingsPage *settings.Page
	videoPage    *playervideo.Page
	libraryPage  *library.Page
	historyPage  *history.Page
	audioPage    *playeraudio.Page
	iptvPage     *iptv.Page
	browsePage   *iptv.BrowsePage
	playlistPage *playlist.Page
	pluginsPage  *plugins.Page
	pluginMgr    *service.PluginManager
)

// Init 由组合根在窗口创建前调用：保存依赖并构造依赖型页面。
func Init(d Deps) {
	deps = d
	// Toast 总线初始化（FR-27：AppError → 本地化 Toast）
	viewmodel.InitToastBus(func() locales.Messages {
		return locales.In(mygo.App.Locale())
	})
	settingsPage = settings.NewPage(d.Settings)
	settingsPage.OnThemeChange = func(mode string) { state.themeMode = mode }
	videoPage = playervideo.NewPage(d.Playback, d.Settings)
	videoPage.OnClose = func() { state.navigate(routeLibrary) }
	libraryPage = library.NewPage(d.Library, d.Playback)
	historyPage = history.NewPage(d.Library, d.Playback)
	audioPage = playeraudio.NewPage(d.Playback, d.Settings)
	netSvc := service.NewNetworkService(d.Playback)
	iptvSvc := service.NewIPTVService(d.Library.Repo(), &m3u.Parser{}, d.Playback)
	iptvPage = iptv.NewPage(netSvc)
	browsePage = iptv.NewBrowsePage(iptvSvc)
	playlistSvc := service.NewPlaylistService(d.Library.Repo())
	playlistPage = playlist.NewPage(d.Playback, playlistSvc)
	pluginMgr = service.NewPluginManager()
	pluginsPage = plugins.NewPage(pluginMgr)
}

// RegisterPlugin 注册插件到 PluginManager。
func RegisterPlugin(p plugin.Plugin) error {
	return pluginMgr.Register(p)
}

// SetWindow 注入主窗口（WhenReady 创建窗口后由组合根调用）。
func SetWindow(win *mygo.Window) {
	videoPage.SetWindow(win)
}

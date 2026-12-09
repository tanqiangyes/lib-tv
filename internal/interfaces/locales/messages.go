// Package locales 集中管理全部用户可见文案。
//
// 当前仅内置 zh-Hans 文案集；#004 将替换为 MyGo catalogs 四语言包
// （zh-Hans/en/ja/ko）并接入构建期键校验。视图层禁止硬编码文案。
package locales

// Messages 是界面全部文案的集合。
type Messages struct {
	AppName string

	NavLibrary  string
	NavIPTV     string
	NavPlaylist string
	NavHistory  string
	NavPlugins  string
	NavSettings string

	LibraryTitle       string
	LibraryEmptyTitle  string
	LibraryEmptyHint   string
	IPTVTitle          string
	IPTVEmptyTitle     string
	IPTVEmptyHint      string
	PlaylistTitle      string
	PlaylistEmptyTitle string
	PlaylistEmptyHint  string
	HistoryTitle       string
	HistoryEmptyTitle  string
	HistoryEmptyHint   string
	PluginsTitle       string
	PluginsEmptyTitle  string
	PluginsEmptyHint   string
	SettingsTitle      string

	PlayerVideoTitle       string
	PlayerVideoEmptyTitle  string
	PlayerVideoEmptyHint   string
	PlayerAudioTitle       string
	PlayerAudioEmptyTitle  string
	PlayerAudioEmptyHint   string

	TitleBarToggleSidebar string
}

// In 返回对应语言标签的文案集。
// 当前对任意 tag 回退 zh-Hans；#004 引入四语言目录后按 tag 分发。
func In(tag string) Messages { return zhHans }

var zhHans = Messages{
	AppName: "LibTV",

	NavLibrary:  "媒体库",
	NavIPTV:     "网络直播",
	NavPlaylist: "播放列表",
	NavHistory:  "最近播放",
	NavPlugins:  "插件",
	NavSettings: "设置",

	LibraryTitle:       "媒体库",
	LibraryEmptyTitle:  "媒体库为空",
	LibraryEmptyHint:   "添加本地目录，扫描你的视频与音乐",
	IPTVTitle:          "网络直播",
	IPTVEmptyTitle:     "暂无直播源",
	IPTVEmptyHint:      "导入 m3u/m3u8 播放列表开始观看",
	PlaylistTitle:      "播放列表",
	PlaylistEmptyTitle: "暂无播放列表",
	PlaylistEmptyHint:  "创建列表，收藏你想看想听的内容",
	HistoryTitle:       "最近播放",
	HistoryEmptyTitle:  "暂无播放记录",
	HistoryEmptyHint:   "播放过的内容会出现在这里",
	PluginsTitle:       "插件",
	PluginsEmptyTitle:  "暂无插件",
	PluginsEmptyHint:   "安装插件扩展内容源与元数据能力",
	SettingsTitle:      "设置",

	PlayerVideoTitle:      "视频播放",
	PlayerVideoEmptyTitle: "视频播放器",
	PlayerVideoEmptyHint:  "选择一个视频开始播放",
	PlayerAudioTitle:      "正在播放",
	PlayerAudioEmptyTitle: "音频播放器",
	PlayerAudioEmptyHint:  "选择一首音乐开始播放",

	TitleBarToggleSidebar: "切换侧栏",
}

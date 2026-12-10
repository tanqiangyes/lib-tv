// Package plugin 定义插件契约：Plugin/ContentSource/MetadataProvider/LyricsProvider/Manager 接口。
//
// 插件通过组合根显式注册（D8），调用统一 10s 超时 + recover() panic 隔离（SPEC §5.4）。
package plugin

import "context"

// Kind 插件能力类型。
type Kind string

const (
	KindContentSource Kind = "content_source"
	KindMetadata      Kind = "metadata"
	KindLyrics        Kind = "lyrics"
)

// Descriptor 插件描述符。
type Descriptor struct {
	ID      string // 插件 ID（唯一）
	Name    string // 插件名称
	Version string // 版本
	Author  string // 作者
	Kinds   []Kind // 能力类型
	DescKey string // 描述 i18n 键
}

// Plugin 插件基础接口（所有插件必须实现）。
type Plugin interface {
	// Descriptor 返回插件描述符。
	Descriptor() Descriptor
	// OnEnable 启用插件回调。
	OnEnable(ctx context.Context) error
	// OnDisable 禁用插件回调。
	OnDisable(ctx context.Context) error
}

// ContentItem 内容源条目（ContentSourcePlugin 搜索结果）。
type ContentItem struct {
	ID    string
	Title string
}

// ContentSource 内容源插件接口（搜索/取流）。
type ContentSource interface {
	Plugin
	// Search 搜索内容。
	Search(ctx context.Context, q string, page int) ([]ContentItem, error)
	// Resolve 解析播放地址。
	Resolve(ctx context.Context, itemID string) (Source, error)
}

// Source 取流结果。
type Source struct {
	URL string
}

// MetadataProvider 元数据补全插件接口。
type MetadataProvider interface {
	Plugin
	// Enrich 补全元数据。
	Enrich(ctx context.Context, m *Metadata) error
}

// Metadata 待补全的元数据。
type Metadata struct {
	Title  string
	Artist string
	Album  string
}

// LyricsProvider 歌词获取插件接口。
type LyricsProvider interface {
	Plugin
	// Find 查找歌词。
	Find(ctx context.Context, track TrackQuery) (*LyricsData, error)
}

// TrackQuery 歌词查询参数。
type TrackQuery struct {
	Title  string
	Artist string
}

// LyricsData 歌词数据。
type LyricsData struct {
	Lines []LyricLine
}

// LyricLine 歌词行。
type LyricLine struct {
	Time float64 // 秒
	Text string
}

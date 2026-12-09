// Package media 定义媒体域基础类型：媒体种类、播放源与媒体条目。
package media

// Kind 媒体种类。
type Kind string

const (
	KindVideo  Kind = "video"
	KindAudio  Kind = "audio"
	KindStream Kind = "stream" // 网络流/直播源（folder_id 为空的条目）
)

// Source 是一次播放的媒体源（本地路径或网络 URL）。
type Source struct {
	URL     string            // 本地绝对路径或 http(s)/HLS 地址
	Kind    Kind              // 来源种类，供引擎选择优化（如直播源低延迟缓冲）
	Headers map[string]string // 可选 HTTP 头（部分直播源需要 Referer/UA）
}

// Valid 校验源可用性：URL 非空且种类合法。
func (s Source) Valid() bool {
	if s.URL == "" {
		return false
	}
	switch s.Kind {
	case KindVideo, KindAudio, KindStream:
		return true
	}
	return false
}

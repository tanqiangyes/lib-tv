package media

import (
	"context"
	"path/filepath"
	"strings"
	"time"
)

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

// 视频扩展名白名单（FR-1）。
var VideoExts = []string{".mp4", ".mkv", ".webm", ".mov", ".avi", ".flv"}

// 音频扩展名白名单（FR-2）。
var AudioExts = []string{".mp3", ".flac", ".aac", ".wav", ".ogg", ".ape", ".m4a"}

// KindByPath 按扩展名识别媒体种类（大小写不敏感）；未知返回 false。
func KindByPath(path string) (Kind, bool) {
	ext := strings.ToLower(filepath.Ext(path))
	if containsStr(VideoExts, ext) {
		return KindVideo, true
	}
	if containsStr(AudioExts, ext) {
		return KindAudio, true
	}
	return "", false
}

func containsStr(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

// TitleFromPath 文件名去扩展名作为默认标题。
func TitleFromPath(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// ChannelGroup 频道分组。
type ChannelGroup struct {
	ID        int64
	Name      string
	CreatedAt time.Time
}

// Channel 频道。
type Channel struct {
	ID         int64
	GroupID    int64
	Name       string
	URL        string
	AltURLs    []string // 备用地址
	LogoURL    string
	IsFavorite bool
	SourceID   string // 导入来源标识（文件路径或订阅 URL）
	CreatedAt  time.Time
}

// Valid 校验频道合法性。
func (c Channel) Valid() bool {
	if c.Name == "" || c.URL == "" {
		return false
	}
	// 校验 URL 是否是有效的 http/https 且包含域名
	if !strings.HasPrefix(c.URL, "http://") && !strings.HasPrefix(c.URL, "https://") {
		return false
	}
	// 检查是否有域名部分（不是简单的 invalid-url）
	if !strings.Contains(c.URL, ".") {
		return false
	}
	return true
}

// AddAltURL 添加备用地址（多源同频道）。
func (c *Channel) AddAltURL(url string) {
	for _, existing := range c.AltURLs {
		if existing == url {
			return
		}
	}
	c.AltURLs = append(c.AltURLs, url)
}

type MediaItem struct {
	ID           int64
	FolderID     int64 // 0 = 无归属（网络流/插件源条目）
	Kind         Kind
	Path         string
	Title        string
	Artist       *string
	Album        *string
	Duration     time.Duration
	Size         int64
	MTime        time.Time // 文件修改时间（扫描指纹，秒精度）
	VideoCodec   string
	AudioCodec   string
	Width        int
	Height       int
	BitrateKbps  int
	SampleRateHz int
	CoverPath    string
	AddedAt      time.Time
	UpdatedAt    time.Time
}

// Folder 媒体库目录。
type Folder struct {
	ID        int64
	Path      string
	Kind      Kind // KindVideo | KindAudio（目录级种类）
	CreatedAt time.Time
}

// Valid 校验目录条目。
func (f Folder) Valid() bool {
	if f.Path == "" {
		return false
	}
	return f.Kind == KindVideo || f.Kind == KindAudio
}

// StoredMeta 扫描 diff 所需的已入库文件元数据（指纹对比用）。
type StoredMeta struct {
	ID    int64
	Size  int64
	MTime time.Time
}

// ScanEvent 扫描进度事件（FR-5：进度可见、可取消；错误不中断整轮）。
type ScanEvent struct {
	Phase      string // "walk" | "apply" | "done"
	FilesDone  int
	FilesTotal int
	Inserted   int
	Updated    int
	Deleted    int
	Error      error
}

// MediaScanner 扫描端口（infrastructure/scanner 实现，增量 diff）。
type MediaScanner interface {
	// Diff 遍历 root 目录并与 known（已入库指纹）比对，返回增量结果。
	// onProgress 在遍历过程中回调（可为 nil）；取消经 ctx。
	Diff(ctx context.Context, root string, kind Kind, known map[string]StoredMeta,
		onProgress func(done, total int)) (DiffResult, error)
}

// DiffResult 增量扫描结果：新增/更新/删除三类操作。
type DiffResult struct {
	ToInsert    []MediaItem // 新文件
	ToUpdate    []MediaItem // size/mtime 变化（保留 id 的完整条目，cover 置空待重建）
	ToUpdateIDs []int64
	ToDeleteIDs []int64 // 磁盘已不存在的条目
}

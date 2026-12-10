package media

import (
	"context"

	"github.com/tanqiangyes/lib-tv/internal/domain/playlist"
)

// LibraryRepository 是媒体库仓储端口（infrastructure/storage/sqlite 实现）。
type LibraryRepository interface {
	// AddFolder 幂等添加目录（path UNIQUE）：已存在返回现有记录。
	AddFolder(ctx context.Context, path string, kind Kind) (Folder, error)
	RemoveFolder(ctx context.Context, id int64) error
	Folder(ctx context.Context, id int64) (Folder, error)
	Folders(ctx context.Context) ([]Folder, error)

	// MediaByFolder 返回目录下全部已入库文件的指纹（扫描 diff 输入）。
	MediaByFolder(ctx context.Context, folderID int64) (map[string]StoredMeta, error)
	// ApplyDiff 落库增量结果：批量事务（每 500 条），返回三类计数。
	ApplyDiff(ctx context.Context, folderID int64, res DiffResult) (inserted, updated, deleted int, err error)
	// UpdateMetadata 更新媒体元数据（技术信息 + 标签 + 封面路径）。
	UpdateMetadata(ctx context.Context, id int64, md *Metadata) error
	// UpdateTags 更新媒体标签（标题/艺术家/专辑）。
	UpdateTags(ctx context.Context, id int64, title, artist, album string) error
	// Search 搜索媒体（支持关键字、类型筛选、排序、分页）。
	Search(ctx context.Context, query SearchQuery) ([]MediaItem, int, error)

	// 历史记录
	AddHistory(ctx context.Context, mediaID int64) error
	History(ctx context.Context, limit int) ([]MediaItem, error)
	ClearHistory(ctx context.Context) error

	// 播放进度（FR-20）
	FindMediaByPath(ctx context.Context, path string) (int64, error)
	SaveProgress(ctx context.Context, mediaID int64, positionMs int64, finished bool) error
	GetProgress(ctx context.Context, mediaID int64) (positionMs int64, finished bool, err error)

	// IPTV
	AddChannelGroup(ctx context.Context, name string) (int64, error)
	AddChannel(ctx context.Context, ch Channel) error
	ChannelGroups(ctx context.Context) ([]ChannelGroup, error)
	Channels(ctx context.Context, groupID int64) ([]Channel, error)
	SearchChannels(ctx context.Context, keyword string) ([]Channel, error)
	ToggleFavorite(ctx context.Context, chID int64) (bool, error)
	FavoriteChannels(ctx context.Context) ([]Channel, error)

	// 播放列表
	CreatePlaylist(ctx context.Context, name string) (playlist.Playlist, error)
	RenamePlaylist(ctx context.Context, id int64, name string) error
	DeletePlaylist(ctx context.Context, id int64) error
	PlaylistItems(ctx context.Context, playlistID int64) ([]playlist.Item, error)
	AddPlaylistItem(ctx context.Context, playlistID, mediaID int64) error
	RemovePlaylistItem(ctx context.Context, playlistID, mediaID int64) error
	ReorderPlaylist(ctx context.Context, playlistID int64, orderedMediaIDs []int64) error
}

// SearchQuery 搜索查询参数。
type SearchQuery struct {
	Keyword  string // 关键字（标题/艺术家/专辑模糊匹配）
	Kind     Kind   // 类型筛选（空 = 全部）
	SortBy   string // 排序字段（title/duration/added_at）
	SortDesc bool   // 降序
	Offset   int    // 分页偏移
	Limit    int    // 分页大小
}

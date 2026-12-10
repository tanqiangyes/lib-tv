package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/domain/playlist"
)

// LibraryRepository 实现 media.LibraryRepository（FR-5，SPEC §5.1）。
type LibraryRepository struct {
	db *sql.DB
}

var _ media.LibraryRepository = (*LibraryRepository)(nil)

func NewLibraryRepository(db *sql.DB) *LibraryRepository {
	return &LibraryRepository{db: db}
}

func nowRFC() string { return time.Now().UTC().Format(time.RFC3339) }

// AddFolder 幂等添加目录（path UNIQUE）：已存在返回现有记录。
func (r *LibraryRepository) AddFolder(ctx context.Context, path string, kind media.Kind) (media.Folder, error) {
	now := nowRFC()
	if _, err := r.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO library_folders (path, kind, created_at) VALUES (?, ?, ?)`,
		path, string(kind), now); err != nil {
		return media.Folder{}, fmt.Errorf("insert folder: %w", err)
	}
	var f media.Folder
	var kindStr, createdAtStr string
	err := r.db.QueryRowContext(ctx,
		`SELECT id, path, kind, created_at FROM library_folders WHERE path = ?`, path).
		Scan(&f.ID, &f.Path, &kindStr, &createdAtStr)
	if err != nil {
		return media.Folder{}, fmt.Errorf("select folder: %w", err)
	}
	f.Kind = media.Kind(kindStr)
	f.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
	return f, nil
}

// RemoveFolder 删除目录（media_items 经 FK 级联清理）。
func (r *LibraryRepository) RemoveFolder(ctx context.Context, id int64) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM library_folders WHERE id = ?`, id); err != nil {
		return fmt.Errorf("remove folder %d: %w", id, err)
	}
	return nil
}

func (r *LibraryRepository) Folder(ctx context.Context, id int64) (media.Folder, error) {
	var f media.Folder
	var kindStr, createdAtStr string
	err := r.db.QueryRowContext(ctx,
		`SELECT id, path, kind, created_at FROM library_folders WHERE id = ?`, id).
		Scan(&f.ID, &f.Path, &kindStr, &createdAtStr)
	if err != nil {
		return media.Folder{}, fmt.Errorf("select folder %d: %w", id, err)
	}
	f.Kind = media.Kind(kindStr)
	f.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
	return f, nil
}

func (r *LibraryRepository) Folders(ctx context.Context) ([]media.Folder, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, path, kind, created_at FROM library_folders ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("query folders: %w", err)
	}
	defer rows.Close()
	out := []media.Folder{}
	for rows.Next() {
		var f media.Folder
		var kindStr, createdAtStr string
		if err := rows.Scan(&f.ID, &f.Path, &kindStr, &createdAtStr); err != nil {
			return nil, fmt.Errorf("scan folder: %w", err)
		}
		f.Kind = media.Kind(kindStr)
		f.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		out = append(out, f)
	}
	return out, rows.Err()
}

// MediaByFolder 返回目录下全部已入库文件的指纹（path → id/size/mtime）。
func (r *LibraryRepository) MediaByFolder(ctx context.Context, folderID int64) (map[string]media.StoredMeta, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, path, size_bytes, mtime FROM media_items WHERE folder_id = ?`, folderID)
	if err != nil {
		return nil, fmt.Errorf("query media by folder: %w", err)
	}
	defer rows.Close()
	out := make(map[string]media.StoredMeta)
	for rows.Next() {
		var m media.StoredMeta
		var path, mtimeStr string
		if err := rows.Scan(&m.ID, &path, &m.Size, &mtimeStr); err != nil {
			return nil, fmt.Errorf("scan media: %w", err)
		}
		if t, err := time.Parse(time.RFC3339, mtimeStr); err == nil {
			m.MTime = t
		}
		out[path] = m
	}
	return out, rows.Err()
}

// ApplyDiff 落库增量结果：每 500 条一个事务（SPEC §5.1 步骤 4）。
// 更新条目 size/mtime/updated_at 并置空 cover_path（待重建缩略图，#036）。
func (r *LibraryRepository) ApplyDiff(ctx context.Context, folderID int64, res media.DiffResult) (inserted, updated, deleted int, err error) {
	apply := func(fn func(tx *sql.Tx) error) error {
		tx, err := r.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin tx: %w", err)
		}
		if err := fn(tx); err != nil {
			_ = tx.Rollback()
			return err
		}
		return tx.Commit()
	}

	// 插入（批量）
	for start := 0; start < len(res.ToInsert); start += 500 {
		end := min(start+500, len(res.ToInsert))
		batch := res.ToInsert[start:end]
		if err := apply(func(tx *sql.Tx) error {
			for _, it := range batch {
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO media_items (folder_id, kind, path, title, size_bytes, mtime, added_at, updated_at)
					 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
					folderID, string(it.Kind), it.Path, it.Title, it.Size,
					it.MTime.Format(time.RFC3339), it.AddedAt.Format(time.RFC3339), it.AddedAt.Format(time.RFC3339)); err != nil {
					return fmt.Errorf("insert media %q: %w", it.Path, err)
				}
				inserted++
			}
			return nil
		}); err != nil {
			return inserted, updated, deleted, err
		}
	}

	// 更新（size/mtime 变化：置空封面待重建）
	for start := 0; start < len(res.ToUpdateIDs); start += 500 {
		end := min(start+500, len(res.ToUpdateIDs))
		ids := res.ToUpdateIDs[start:end]
		items := res.ToUpdate[start:end]
		if err := apply(func(tx *sql.Tx) error {
			for i, id := range ids {
				if _, err := tx.ExecContext(ctx,
					`UPDATE media_items SET size_bytes = ?, mtime = ?, updated_at = ?, cover_path = NULL WHERE id = ?`,
					items[i].Size, items[i].MTime.Format(time.RFC3339), nowRFC(), id); err != nil {
					return fmt.Errorf("update media %d: %w", id, err)
				}
				updated++
			}
			return nil
		}); err != nil {
			return inserted, updated, deleted, err
		}
	}

	// 删除（级联清理 progress/history 引用）
	for start := 0; start < len(res.ToDeleteIDs); start += 500 {
		end := min(start+500, len(res.ToDeleteIDs))
		ids := res.ToDeleteIDs[start:end]
		if err := apply(func(tx *sql.Tx) error {
			for _, id := range ids {
				if _, err := tx.ExecContext(ctx, `DELETE FROM media_items WHERE id = ?`, id); err != nil {
					return fmt.Errorf("delete media %d: %w", id, err)
				}
				deleted++
			}
			return nil
		}); err != nil {
			return inserted, updated, deleted, err
		}
	}
	return inserted, updated, deleted, nil
}

// UpdateMetadata 更新媒体元数据（技术信息 + 标签 + 封面路径）。
func (r *LibraryRepository) UpdateMetadata(ctx context.Context, id int64, md *media.Metadata) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE media_items SET
			title = COALESCE(NULLIF(?, ''), title),
			artist = ?,
			album = ?,
			duration_ms = CASE WHEN ? > 0 THEN CAST(? * 1000 AS INTEGER) ELSE duration_ms END,
			video_codec = ?,
			audio_codec = ?,
			width = ?,
			height = ?,
			bitrate_kbps = ?,
			sample_rate_hz = ?,
			cover_path = ?,
			updated_at = ?
		WHERE id = ?
	`,
		md.Title,
		md.Artist,
		md.Album,
		md.Duration, md.Duration,
		md.VideoCodec,
		md.AudioCodec,
		md.Width,
		md.Height,
		md.BitrateKbps,
		md.SampleRateHz,
		string(md.CoverData), // CoverData 存储封面路径
		nowRFC(),
		id,
	)
	if err != nil {
		return fmt.Errorf("update metadata %d: %w", id, err)
	}
	return nil
}

// UpdateTags 更新媒体标签（标题/艺术家/专辑）。
func (r *LibraryRepository) UpdateTags(ctx context.Context, id int64, title, artist, album string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE media_items SET
			title = COALESCE(NULLIF(?, ''), title),
			artist = COALESCE(NULLIF(?, ''), artist),
			album = COALESCE(NULLIF(?, ''), album),
			updated_at = ?
		WHERE id = ?
	`,
		title,
		artist,
		album,
		nowRFC(),
		id,
	)
	if err != nil {
		return fmt.Errorf("update tags %d: %w", id, err)
	}
	return nil
}

// Search 搜索媒体（支持关键字、类型筛选、排序、分页）。
func (r *LibraryRepository) Search(ctx context.Context, query media.SearchQuery) ([]media.MediaItem, int, error) {
	// 构建 WHERE 条件
	where := []string{"1=1"}
	args := []interface{}{}

	if query.Keyword != "" {
		where = append(where, "(title LIKE ? OR artist LIKE ? OR album LIKE ?)")
		keyword := "%" + query.Keyword + "%"
		args = append(args, keyword, keyword, keyword)
	}
	if query.Kind != "" {
		where = append(where, "kind = ?")
		args = append(args, string(query.Kind))
	}

	whereClause := strings.Join(where, " AND ")

	// 排序
	orderBy := "title ASC"
	if query.SortBy != "" {
		direction := "ASC"
		if query.SortDesc {
			direction = "DESC"
		}
		switch query.SortBy {
		case "title":
			orderBy = "title " + direction
		case "duration":
			orderBy = "duration_ms " + direction
		case "added_at":
			orderBy = "added_at " + direction
		}
	}

	// 查询总数
	var total int
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM media_items WHERE %s", whereClause)
	if err := r.db.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count media: %w", err)
	}

	// 查询数据
	limit := query.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := query.Offset
	if offset < 0 {
		offset = 0
	}

	querySQL := fmt.Sprintf(`
		SELECT id, folder_id, kind, path, title, artist, album, duration_ms, size_bytes,
		       video_codec, audio_codec, width, height, bitrate_kbps, sample_rate_hz,
		       cover_path, added_at, updated_at
		FROM media_items
		WHERE %s
		ORDER BY %s
		LIMIT ? OFFSET ?
	`, whereClause, orderBy)
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, querySQL, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("search media: %w", err)
	}
	defer rows.Close()

	items := []media.MediaItem{}
	for rows.Next() {
		var item media.MediaItem
		var artist, album, videoCodec, audioCodec, coverPath sql.NullString
		var addedAtStr, updatedAtStr string

		if err := rows.Scan(
			&item.ID, &item.FolderID, &item.Kind, &item.Path, &item.Title,
			&artist, &album, &item.Duration, &item.Size,
			&videoCodec, &audioCodec, &item.Width, &item.Height,
			&item.BitrateKbps, &item.SampleRateHz,
			&coverPath, &addedAtStr, &updatedAtStr,
		); err != nil {
			return nil, 0, fmt.Errorf("scan media: %w", err)
		}

		if artist.Valid {
			item.Artist = &artist.String
		}
		if album.Valid {
			item.Album = &album.String
		}
		if videoCodec.Valid {
			item.VideoCodec = videoCodec.String
		}
		if audioCodec.Valid {
			item.AudioCodec = audioCodec.String
		}
		if coverPath.Valid {
			item.CoverPath = coverPath.String
		}
		item.AddedAt, _ = time.Parse(time.RFC3339, addedAtStr)
		item.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

		items = append(items, item)
	}

	return items, total, rows.Err()
}

// AddHistory 添加播放历史记录。
func (r *LibraryRepository) AddHistory(ctx context.Context, mediaID int64) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO play_history (media_id, played_at) VALUES (?, ?)`,
		mediaID, nowRFC())
	if err != nil {
		return fmt.Errorf("add history: %w", err)
	}
	return nil
}

// History 查询播放历史（按时间倒序）。
func (r *LibraryRepository) History(ctx context.Context, limit int) ([]media.MediaItem, error) {
	if limit <= 0 {
		limit = 100
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT m.id, m.folder_id, m.kind, m.path, m.title, m.artist, m.album,
		       m.duration_ms, m.size_bytes, m.video_codec, m.audio_codec,
		       m.width, m.height, m.bitrate_kbps, m.sample_rate_hz,
		       m.cover_path, m.added_at, m.updated_at
		FROM play_history h
		INNER JOIN media_items m ON h.media_id = m.id
		ORDER BY h.played_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("query history: %w", err)
	}
	defer rows.Close()

	items := []media.MediaItem{}
	for rows.Next() {
		var item media.MediaItem
		var artist, album, videoCodec, audioCodec, coverPath sql.NullString
		var addedAtStr, updatedAtStr string

		if err := rows.Scan(
			&item.ID, &item.FolderID, &item.Kind, &item.Path, &item.Title,
			&artist, &album, &item.Duration, &item.Size,
			&videoCodec, &audioCodec, &item.Width, &item.Height,
			&item.BitrateKbps, &item.SampleRateHz,
			&coverPath, &addedAtStr, &updatedAtStr,
		); err != nil {
			return nil, fmt.Errorf("scan history: %w", err)
		}

		if artist.Valid {
			item.Artist = &artist.String
		}
		if album.Valid {
			item.Album = &album.String
		}
		if videoCodec.Valid {
			item.VideoCodec = videoCodec.String
		}
		if audioCodec.Valid {
			item.AudioCodec = audioCodec.String
		}
		if coverPath.Valid {
			item.CoverPath = coverPath.String
		}
		item.AddedAt, _ = time.Parse(time.RFC3339, addedAtStr)
		item.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

		items = append(items, item)
	}
	return items, rows.Err()
}

// ClearHistory 清空播放历史。
func (r *LibraryRepository) ClearHistory(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM play_history`)
	if err != nil {
		return fmt.Errorf("clear history: %w", err)
	}
	return nil
}

// FindMediaByPath 按路径查询媒体 ID（播放服务 → 进度落库）。
func (r *LibraryRepository) FindMediaByPath(ctx context.Context, path string) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `SELECT id FROM media_items WHERE path = ?`, path).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("find media by path: %w", err)
	}
	return id, nil
}

// SaveProgress 保存播放进度（upsert，FR-20）。
func (r *LibraryRepository) SaveProgress(ctx context.Context, mediaID int64, positionMs int64, finished bool) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO play_progress (media_id, position_ms, finished, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(media_id) DO UPDATE SET
			position_ms = excluded.position_ms,
			finished = excluded.finished,
			updated_at = excluded.updated_at
	`, mediaID, positionMs, finished, nowRFC())
	if err != nil {
		return fmt.Errorf("save progress %d: %w", mediaID, err)
	}
	return nil
}

// GetProgress 查询播放进度。
func (r *LibraryRepository) GetProgress(ctx context.Context, mediaID int64) (int64, bool, error) {
	var posMs int64
	var finished bool
	err := r.db.QueryRowContext(ctx,
		`SELECT position_ms, finished FROM play_progress WHERE media_id = ?`, mediaID).
		Scan(&posMs, &finished)
	if err != nil {
		return 0, false, fmt.Errorf("get progress %d: %w", mediaID, err)
	}
	return posMs, finished, nil
}

// CreatePlaylist 创建播放列表。
func (r *LibraryRepository) CreatePlaylist(ctx context.Context, name string) (playlist.Playlist, error) {
	now := nowRFC()
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO playlists (name, created_at, updated_at) VALUES (?, ?, ?)`, name, now, now)
	if err != nil {
		return playlist.Playlist{}, fmt.Errorf("create playlist: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return playlist.Playlist{}, fmt.Errorf("get playlist id: %w", err)
	}
	return playlist.Playlist{ID: id, Name: name, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

// RenamePlaylist 重命名播放列表。
func (r *LibraryRepository) RenamePlaylist(ctx context.Context, id int64, name string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE playlists SET name = ?, updated_at = ? WHERE id = ?`, name, nowRFC(), id)
	if err != nil {
		return fmt.Errorf("rename playlist %d: %w", id, err)
	}
	return nil
}

// DeletePlaylist 删除播放列表（级联清理条目）。
func (r *LibraryRepository) DeletePlaylist(ctx context.Context, id int64) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM playlists WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete playlist %d: %w", id, err)
	}
	return nil
}

// PlaylistItems 查询播放列表条目（按 position 排序）。
func (r *LibraryRepository) PlaylistItems(ctx context.Context, playlistID int64) ([]playlist.Item, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT playlist_id, media_id, position FROM playlist_items
		WHERE playlist_id = ? ORDER BY position
	`, playlistID)
	if err != nil {
		return nil, fmt.Errorf("query playlist items: %w", err)
	}
	defer rows.Close()
	out := []playlist.Item{}
	for rows.Next() {
		var item playlist.Item
		if err := rows.Scan(&item.PlaylistID, &item.MediaID, &item.Position); err != nil {
			return nil, fmt.Errorf("scan playlist item: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// AddPlaylistItem 添加播放列表条目。
func (r *LibraryRepository) AddPlaylistItem(ctx context.Context, playlistID, mediaID int64) error {
	// 计算下一个 position
	var maxPos int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), -1) FROM playlist_items WHERE playlist_id = ?`, playlistID).
		Scan(&maxPos)
	if err != nil {
		return fmt.Errorf("get max position: %w", err)
	}
	_, err = r.db.ExecContext(ctx,
		`INSERT OR REPLACE INTO playlist_items (playlist_id, media_id, position) VALUES (?, ?, ?)`,
		playlistID, mediaID, maxPos+1)
	if err != nil {
		return fmt.Errorf("add playlist item: %w", err)
	}
	return nil
}

// RemovePlaylistItem 移除播放列表条目。
func (r *LibraryRepository) RemovePlaylistItem(ctx context.Context, playlistID, mediaID int64) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM playlist_items WHERE playlist_id = ? AND media_id = ?`,
		playlistID, mediaID)
	if err != nil {
		return fmt.Errorf("remove playlist item: %w", err)
	}
	return nil
}

// ReorderPlaylist 重排播放列表条目（orderedMediaIDs 为新顺序）。
func (r *LibraryRepository) ReorderPlaylist(ctx context.Context, playlistID int64, orderedMediaIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	for i, mediaID := range orderedMediaIDs {
		if _, err := tx.ExecContext(ctx,
			`UPDATE playlist_items SET position = ? WHERE playlist_id = ? AND media_id = ?`,
			i, playlistID, mediaID); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("reorder item %d: %w", mediaID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit reorder: %w", err)
	}
	return nil
}

// AddChannelGroup 添加频道分组。
func (r *LibraryRepository) AddChannelGroup(ctx context.Context, name string) (int64, error) {
	now := nowRFC()
	_, err := r.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO channel_groups (name, created_at) VALUES (?, ?)`, name, now)
	if err != nil {
		return 0, fmt.Errorf("insert channel group: %w", err)
	}
	var id int64
	err = r.db.QueryRowContext(ctx,
		`SELECT id FROM channel_groups WHERE name = ?`, name).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("select channel group: %w", err)
	}
	return id, nil
}

// AddChannel 添加频道。
func (r *LibraryRepository) AddChannel(ctx context.Context, ch media.Channel) error {
	now := nowRFC()
	altURLsJSON, _ := json.Marshal(ch.AltURLs)
	_, err := r.db.ExecContext(ctx, `
		INSERT OR REPLACE INTO channels
		(group_id, name, url, alt_urls, logo_url, is_favorite, source_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`,
		ch.GroupID, ch.Name, ch.URL, string(altURLsJSON), ch.LogoURL,
		ch.IsFavorite, ch.SourceID, now)
	if err != nil {
		return fmt.Errorf("insert channel %q: %w", ch.Name, err)
	}
	return nil
}

// ChannelGroups 查询全部频道分组。
func (r *LibraryRepository) ChannelGroups(ctx context.Context) ([]media.ChannelGroup, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, created_at FROM channel_groups ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("query channel groups: %w", err)
	}
	defer rows.Close()
	out := []media.ChannelGroup{}
	for rows.Next() {
		var g media.ChannelGroup
		var createdAtStr string
		if err := rows.Scan(&g.ID, &g.Name, &createdAtStr); err != nil {
			return nil, fmt.Errorf("scan channel group: %w", err)
		}
		g.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		out = append(out, g)
	}
	return out, rows.Err()
}

// Channels 查询指定分组的频道。
func (r *LibraryRepository) Channels(ctx context.Context, groupID int64) ([]media.Channel, error) {
	where := "1=1"
	args := []interface{}{}
	if groupID > 0 {
		where = "group_id = ?"
		args = append(args, groupID)
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, group_id, name, url, alt_urls, logo_url, is_favorite, source_id, created_at
		FROM channels
		WHERE `+where+`
		ORDER BY name
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("query channels: %w", err)
	}
	defer rows.Close()
	return scanChannels(rows)
}

// SearchChannels 搜索频道（名称模糊匹配）。
func (r *LibraryRepository) SearchChannels(ctx context.Context, keyword string) ([]media.Channel, error) {
	keyword = "%" + keyword + "%"
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, group_id, name, url, alt_urls, logo_url, is_favorite, source_id, created_at
		FROM channels
		WHERE name LIKE ?
		ORDER BY name
	`, keyword)
	if err != nil {
		return nil, fmt.Errorf("search channels: %w", err)
	}
	defer rows.Close()
	return scanChannels(rows)
}

// ToggleFavorite 切换频道收藏状态，返回新状态。
func (r *LibraryRepository) ToggleFavorite(ctx context.Context, chID int64) (bool, error) {
	var newFavorite bool
	err := r.db.QueryRowContext(ctx, `
		UPDATE channels SET is_favorite = CASE WHEN is_favorite = 1 THEN 0 ELSE 1 END
		WHERE id = ?
		RETURNING is_favorite
	`, chID).Scan(&newFavorite)
	if err != nil {
		return false, fmt.Errorf("toggle favorite %d: %w", chID, err)
	}
	return newFavorite, nil
}

// FavoriteChannels 查询收藏的频道。
func (r *LibraryRepository) FavoriteChannels(ctx context.Context) ([]media.Channel, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, group_id, name, url, alt_urls, logo_url, is_favorite, source_id, created_at
		FROM channels
		WHERE is_favorite = 1
		ORDER BY name
	`)
	if err != nil {
		return nil, fmt.Errorf("query favorite channels: %w", err)
	}
	defer rows.Close()
	return scanChannels(rows)
}

// scanChannels 扫描频道列表。
func scanChannels(rows *sql.Rows) ([]media.Channel, error) {
	items := []media.Channel{}
	for rows.Next() {
		var ch media.Channel
		var altURLsJSON, logoURL, sourceID, createdAtStr string
		var groupID sql.NullInt64
		var isFavorite sql.NullBool

		if err := rows.Scan(
			&ch.ID, &groupID, &ch.Name, &ch.URL, &altURLsJSON,
			&logoURL, &isFavorite, &sourceID, &createdAtStr,
		); err != nil {
			return nil, fmt.Errorf("scan channel: %w", err)
		}

		if groupID.Valid {
			ch.GroupID = groupID.Int64
		}
		if altURLsJSON != "" {
			json.Unmarshal([]byte(altURLsJSON), &ch.AltURLs)
		}
		if logoURL != "" {
			ch.LogoURL = logoURL
		}
		if isFavorite.Valid {
			ch.IsFavorite = isFavorite.Bool
		}
		if sourceID != "" {
			ch.SourceID = sourceID
		}
		ch.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)

		items = append(items, ch)
	}
	return items, rows.Err()
}

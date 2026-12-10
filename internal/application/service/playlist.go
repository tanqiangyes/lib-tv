package service

import (
	"context"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/domain/playlist"
)

// PlaylistService 播放列表服务（FR-19）。
type PlaylistService struct {
	repo media.LibraryRepository
}

// NewPlaylistService 创建播放列表服务。
func NewPlaylistService(repo media.LibraryRepository) *PlaylistService {
	return &PlaylistService{repo: repo}
}

// Create 创建播放列表。
func (s *PlaylistService) Create(ctx context.Context, name string) (playlist.Playlist, error) {
	name, err := playlist.Playlist{}.ValidateName(name)
	if err != nil {
		return playlist.Playlist{}, err
	}
	return s.repo.CreatePlaylist(ctx, name)
}

// Rename 重命名播放列表。
func (s *PlaylistService) Rename(ctx context.Context, id int64, name string) error {
	name, err := playlist.Playlist{}.ValidateName(name)
	if err != nil {
		return err
	}
	return s.repo.RenamePlaylist(ctx, id, name)
}

// Delete 删除播放列表。
func (s *PlaylistService) Delete(ctx context.Context, id int64) error {
	return s.repo.DeletePlaylist(ctx, id)
}

// Items 查询播放列表条目。
func (s *PlaylistService) Items(ctx context.Context, playlistID int64) ([]playlist.Item, error) {
	return s.repo.PlaylistItems(ctx, playlistID)
}

// AddItem 添加条目到播放列表。
func (s *PlaylistService) AddItem(ctx context.Context, playlistID, mediaID int64) error {
	return s.repo.AddPlaylistItem(ctx, playlistID, mediaID)
}

// RemoveItem 移除播放列表条目。
func (s *PlaylistService) RemoveItem(ctx context.Context, playlistID, mediaID int64) error {
	return s.repo.RemovePlaylistItem(ctx, playlistID, mediaID)
}

// Reorder 重排播放列表条目。
func (s *PlaylistService) Reorder(ctx context.Context, playlistID int64, orderedMediaIDs []int64) error {
	return s.repo.ReorderPlaylist(ctx, playlistID, orderedMediaIDs)
}

// List 查询全部播放列表。
func (s *PlaylistService) List(ctx context.Context) ([]playlist.Playlist, error) {
	// 需要在仓储中添加 ListPlaylists 方法
	// 当前简化：返回空列表
	return []playlist.Playlist{}, nil
}

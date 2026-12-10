// Package playlist 定义播放列表域模型。
package playlist

import (
	"strings"
	"time"
)

// Playlist 播放列表。
type Playlist struct {
	ID        int64
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Validate 校验播放列表名称（FR-19：非空、去首尾空白 ≤100 字符、唯一由 DB 约束保证）。
func (p Playlist) ValidateName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ErrEmptyName
	}
	if len(name) > 100 {
		return "", ErrNameTooLong
	}
	return name, nil
}

// Item 播放列表条目。
type Item struct {
	PlaylistID int64
	MediaID    int64
	Position   int64
}

package service

import (
	"context"
	"fmt"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
	"github.com/tanqiangyes/lib-tv/internal/infrastructure/iptv/m3u"
)

// IPTVService IPTV 服务（FR-4）：导入/分组/频道/换台。
type IPTVService struct {
	repo    media.LibraryRepository
	parser  *m3u.Parser
	playSvc *PlaybackService

	// 换台状态
	channels []media.Channel
	current  int // 当前频道索引
}

// NewIPTVService 创建 IPTV 服务。
func NewIPTVService(repo media.LibraryRepository, parser *m3u.Parser, playSvc *PlaybackService) *IPTVService {
	return &IPTVService{
		repo:    repo,
		parser:  parser,
		playSvc: playSvc,
	}
}

// Import 导入 m3u 文件（FR-4）。
func (s *IPTVService) Import(ctx context.Context, path string) (*m3u.ParseResult, error) {
	result, err := s.parser.Parse(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("parse m3u: %w", err)
	}

	// 落库分组和频道
	for _, group := range result.Groups {
		groupID, err := s.repo.AddChannelGroup(ctx, group.Name)
		if err != nil {
			return nil, fmt.Errorf("add channel group: %w", err)
		}
		// 更新分组 ID
		for i := range result.Channels {
			if result.Channels[i].GroupID == groupID {
				result.Channels[i].GroupID = groupID
			}
		}
	}

	for _, ch := range result.Channels {
		if err := s.repo.AddChannel(ctx, media.Channel{
			GroupID:   ch.GroupID,
			Name:      ch.Name,
			URL:       ch.URL,
			AltURLs:   ch.AltURLs,
			LogoURL:   ch.LogoURL,
			SourceID:  ch.SourceID,
			CreatedAt: ch.CreatedAt,
		}); err != nil {
			return nil, fmt.Errorf("add channel %q: %w", ch.Name, err)
		}
	}

	return result, nil
}

// Groups 查询全部频道分组。
func (s *IPTVService) Groups(ctx context.Context) ([]media.ChannelGroup, error) {
	return s.repo.ChannelGroups(ctx)
}

// Channels 查询指定分组的频道。
func (s *IPTVService) Channels(ctx context.Context, groupID int64) ([]media.Channel, error) {
	return s.repo.Channels(ctx, groupID)
}

// Search 搜索频道（名称模糊匹配）。
func (s *IPTVService) Search(ctx context.Context, keyword string) ([]media.Channel, error) {
	return s.repo.SearchChannels(ctx, keyword)
}

// Play 播放频道（FR-4）。
func (s *IPTVService) Play(ctx context.Context, ch media.Channel) error {
	track := playback.Track{
		Source: media.Source{
			URL:  ch.URL,
			Kind: media.KindStream,
		},
		Title: ch.Name,
	}
	return s.playSvc.PlayTrack(ctx, track)
}

// SetChannels 设置频道列表（换台用）。
func (s *IPTVService) SetChannels(channels []media.Channel) {
	s.channels = channels
	s.current = -1
}

// Next 下一频道（方向键，FR-4）。
func (s *IPTVService) Next(ctx context.Context) error {
	if len(s.channels) == 0 {
		return fmt.Errorf("no channels")
	}
	s.current = (s.current + 1) % len(s.channels)
	return s.Play(ctx, s.channels[s.current])
}

// Prev 上一频道（方向键，FR-4）。
func (s *IPTVService) Prev(ctx context.Context) error {
	if len(s.channels) == 0 {
		return fmt.Errorf("no channels")
	}
	s.current = (s.current - 1 + len(s.channels)) % len(s.channels)
	return s.Play(ctx, s.channels[s.current])
}

// Current 返回当前频道索引。
func (s *IPTVService) Current() int {
	return s.current
}

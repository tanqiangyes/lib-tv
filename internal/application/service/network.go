package service

import (
	"context"
	"fmt"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/domain/network"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
)

// NetworkService 网络流服务（FR-3）：URL 校验、超时重试。
type NetworkService struct {
	playSvc *PlaybackService
}

// NewNetworkService 创建网络流服务。
func NewNetworkService(playSvc *PlaybackService) *NetworkService {
	return &NetworkService{playSvc: playSvc}
}

// OpenStream 打开网络流（URL 校验 + 超时重试，FR-3）。
func (s *NetworkService) OpenStream(ctx context.Context, rawURL string) error {
	// URL 校验
	if !network.ValidStreamURL(rawURL) {
		return fmt.Errorf("invalid URL: %s", rawURL)
	}

	// 构建播放源
	source := media.Source{
		URL:  rawURL,
		Kind: media.KindStream,
	}

	track := playback.Track{
		Source: source,
		Title:  rawURL, // 简化：URL 作为标题
	}

	// 播放（首次尝试）
	if err := s.playSvc.PlayTrack(ctx, track); err != nil {
		return fmt.Errorf("play failed: %w", err)
	}

	// 超时重试（30s Loading 超时后自动重试 1 次，间隔 2s）
	go s.retryAfterTimeout(ctx, track)

	return nil
}

// retryAfterTimeout Loading 超时后自动重试。
func (s *NetworkService) retryAfterTimeout(ctx context.Context, track playback.Track) {
	// 等待 Loading 超时（30s）
	time.Sleep(30 * time.Second)

	// 检查当前状态
	state := s.playSvc.State()
	if state == playback.StateLoading {
		// 仍在 Loading：等待 2s 后重试
		time.Sleep(2 * time.Second)
		_ = s.playSvc.PlayTrack(ctx, track)
	}
}

// StreamType 检测流类型（HLS/HTTP）。
func StreamType(rawURL string) network.StreamType {
	return network.DetectStreamType(rawURL)
}

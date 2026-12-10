package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/tanqiangyes/lib-tv/internal/domain/apperr"
	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/infrastructure/metadata"
)

// LibraryService 媒体库编排（FR-5）：目录管理 + 后台扫描调度 + 进度事件扇出。
type LibraryService struct {
	repo    media.LibraryRepository
	scanner media.MediaScanner
	metaSvc *metadata.Service

	mu       sync.Mutex
	scanning bool
	cancel   context.CancelFunc

	subMu sync.Mutex
	subs  map[chan media.ScanEvent]struct{}
}

// Search 搜索媒体（FR-6：关键字/类型筛选/排序/分页）。
func (s *LibraryService) Search(ctx context.Context, query media.SearchQuery) ([]media.MediaItem, int, error) {
	return s.repo.Search(ctx, query)
}

// Repo 返回仓储接口（用于 IPTV 服务）。
func (s *LibraryService) Repo() media.LibraryRepository {
	return s.repo
}

// UpdateTags 更新媒体标签（FR-8：标题/艺术家/专辑）。
func (s *LibraryService) UpdateTags(ctx context.Context, id int64, title, artist, album string) error {
	return s.repo.UpdateTags(ctx, id, title, artist, album)
}

// AddHistory 添加播放历史（FR-21）。
func (s *LibraryService) AddHistory(ctx context.Context, mediaID int64) error {
	return s.repo.AddHistory(ctx, mediaID)
}

// History 查询播放历史（FR-21）。
func (s *LibraryService) History(ctx context.Context, limit int) ([]media.MediaItem, error) {
	return s.repo.History(ctx, limit)
}

// ClearHistory 清空播放历史（FR-21）。
func (s *LibraryService) ClearHistory(ctx context.Context) error {
	return s.repo.ClearHistory(ctx)
}

// SaveProgress 保存播放进度（FR-20）。
func (s *LibraryService) SaveProgress(ctx context.Context, path string, positionMs int64, finished bool) error {
	mediaID, err := s.repo.FindMediaByPath(ctx, path)
	if err != nil {
		return err // 非媒体库条目（直接打开的文件）不落库
	}
	return s.repo.SaveProgress(ctx, mediaID, positionMs, finished)
}

// GetResume 获取续播点（FR-20 规则：30s < pos < dur-10s && !finished）。
func (s *LibraryService) GetResume(ctx context.Context, path string, durationSec float64) (float64, bool, error) {
	mediaID, err := s.repo.FindMediaByPath(ctx, path)
	if err != nil {
		return 0, false, err
	}
	posMs, finished, err := s.repo.GetProgress(ctx, mediaID)
	if err != nil || finished {
		return 0, false, err
	}
	posSec := float64(posMs) / 1000
	// FR-20 续播条件：30s < position < duration-10s 且未播完
	if posSec > 30 && durationSec > 0 && posSec < durationSec-10 {
		return posSec, true, nil
	}
	return 0, false, nil
}

// NewLibraryService 构造媒体库服务。
func NewLibraryService(repo media.LibraryRepository, scanner media.MediaScanner, metaSvc *metadata.Service) *LibraryService {
	return &LibraryService{
		repo:    repo,
		scanner: scanner,
		metaSvc: metaSvc,
		subs:    make(map[chan media.ScanEvent]struct{}),
	}
}

// Subscribe 订阅扫描进度事件（缓冲 32，非阻塞发布）。
func (s *LibraryService) Subscribe() <-chan media.ScanEvent {
	ch := make(chan media.ScanEvent, 32)
	s.subMu.Lock()
	defer s.subMu.Unlock()
	s.subs[ch] = struct{}{}
	return ch
}

func (s *LibraryService) publish(ev media.ScanEvent) {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	for ch := range s.subs {
		select {
		case ch <- ev:
		default:
		}
	}
}

// AddFolder 添加媒体库目录（幂等；目录必须存在，FR-5）。
func (s *LibraryService) AddFolder(ctx context.Context, path string, kind media.Kind) (media.Folder, error) {
	if kind != media.KindVideo && kind != media.KindAudio {
		return media.Folder{}, fmt.Errorf("invalid folder kind %q", kind)
	}
	fi, err := os.Stat(path)
	if err != nil {
		return media.Folder{}, apperr.New(apperr.CodeScanFolder, apperr.MsgScanFolder,
			fmt.Errorf("stat %q: %w", path, err))
	}
	if !fi.IsDir() {
		return media.Folder{}, apperr.New(apperr.CodeScanFolder, apperr.MsgScanFolder,
			errors.New("path is not a directory: "+path))
	}
	return s.repo.AddFolder(ctx, path, kind)
}

// RemoveFolder 移除目录（级联清理条目，确认弹窗由 UI 层负责）。
func (s *LibraryService) RemoveFolder(ctx context.Context, id int64) error {
	return s.repo.RemoveFolder(ctx, id)
}

// Folders 全部媒体库目录。
func (s *LibraryService) Folders(ctx context.Context) ([]media.Folder, error) {
	return s.repo.Folders(ctx)
}

// Scanning 是否有扫描任务在执行。
func (s *LibraryService) Scanning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.scanning
}

// StartScan 异步扫描指定目录（防重入；进度经 Subscribe 事件上抛）。
func (s *LibraryService) StartScan(ctx context.Context, folderID int64) error {
	s.mu.Lock()
	if s.scanning {
		s.mu.Unlock()
		return errors.New("scan already running")
	}
	s.scanning = true
	jobCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	s.cancel = cancel
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			s.scanning = false
			s.cancel = nil
			s.mu.Unlock()
			cancel()
		}()
		s.runScan(jobCtx, folderID)
	}()
	return nil
}

// ScanAll 异步扫描全部目录（顺序执行）。
func (s *LibraryService) ScanAll(ctx context.Context) error {
	folders, err := s.Folders(ctx)
	if err != nil {
		return err
	}
	if len(folders) == 0 {
		return nil
	}
	s.mu.Lock()
	if s.scanning {
		s.mu.Unlock()
		return errors.New("scan already running")
	}
	s.scanning = true
	jobCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	s.cancel = cancel
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			s.scanning = false
			s.cancel = nil
			s.mu.Unlock()
			cancel()
		}()
		for _, f := range folders {
			if jobCtx.Err() != nil {
				return
			}
			s.runScan(jobCtx, f.ID)
		}
	}()
	return nil
}

// runScan 单目录扫描全流程（SPEC §5.1 步骤 1-4）。
func (s *LibraryService) runScan(ctx context.Context, folderID int64) {
	s.publish(media.ScanEvent{Phase: "start"})

	folder, err := s.repo.Folder(ctx, folderID)
	if err != nil {
		s.publish(media.ScanEvent{Phase: "done", Error: err})
		return
	}
	known, err := s.repo.MediaByFolder(ctx, folderID)
	if err != nil {
		s.publish(media.ScanEvent{Phase: "done", Error: err})
		return
	}

	res, err := s.scanner.Diff(ctx, folder.Path, folder.Kind, known,
		func(done, total int) {
			s.publish(media.ScanEvent{Phase: "walk", FilesDone: done, FilesTotal: total})
		})
	if err != nil {
		s.publish(media.ScanEvent{Phase: "done", Error: err})
		return
	}

	inserted, updated, deleted, err := s.repo.ApplyDiff(ctx, folderID, res)
	if err != nil {
		s.publish(media.ScanEvent{Phase: "done", Error: err})
		return
	}
	s.publish(media.ScanEvent{Phase: "done", Inserted: inserted, Updated: updated, Deleted: deleted})

	// 异步提取元数据（新增和更新的条目）
	if s.metaSvc != nil {
		go s.extractMetadata(ctx, append(res.ToInsert, res.ToUpdate...))
	}
}

// extractMetadata 异步提取媒体元数据（技术信息 + 标签 + 封面）。
func (s *LibraryService) extractMetadata(ctx context.Context, items []media.MediaItem) {
	for _, item := range items {
		if ctx.Err() != nil {
			return
		}
		md, err := s.metaSvc.Extract(ctx, item.Path)
		if err != nil {
			continue // 降级：跳过无元数据的条目
		}
		// 如果没有封面，生成占位封面
		if !md.HasCover() {
			if coverPath, err := s.metaSvc.SavePlaceholder(item.Title); err == nil {
				md.CoverData = []byte(coverPath)
			}
		}
		// 更新数据库
		if err := s.repo.UpdateMetadata(ctx, item.ID, md); err != nil {
			continue // 降级：跳过更新失败的条目
		}
	}
}

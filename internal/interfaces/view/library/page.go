package library

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// Page 媒体库页面。
type Page struct {
	libSvc  *service.LibraryService
	playSvc *service.PlaybackService

	// 状态
	keyword  string
	kind     string // "", "video", "audio"
	sortBy   string // "title", "duration", "added_at"
	sortDesc bool
	items    []media.MediaItem
	total    int
	loading  bool

	// 上一次的搜索条件（用于轮询检测变化）
	lastKeyword string
	lastKind    string
	lastSortBy  string

	// 详情抽屉
	detail *DetailDrawer
}

// NewPage 创建媒体库页面。
func NewPage(libSvc *service.LibraryService, playSvc *service.PlaybackService) *Page {
	return &Page{
		libSvc:  libSvc,
		playSvc: playSvc,
		sortBy:  "title",
		detail:  NewDetailDrawer(libSvc, playSvc),
	}
}

// View 渲染页面。
func (p *Page) View(c *ui.Context) {
	tk := theme.TokensOf(c)
	m := locales.In(c.Locale())

	ui.Column(c).Fill().Gap(16).Padding(16).Children(func() {
		// 工具栏
		p.renderToolbar(c, m, tk)

		// 内容区
		if p.loading {
			p.renderSkeleton(c, tk)
		} else if len(p.items) == 0 {
			p.renderEmpty(c, m, tk)
		} else {
			p.renderGrid(c, tk)
		}
	})

	// 详情抽屉
	p.detail.View(c)
}

// renderToolbar 渲染工具栏（搜索 + 筛选 + 排序）。
func (p *Page) renderToolbar(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Row(c).Gap(12).Children(func() {
		// 搜索框
		field.SearchBar(c, &p.keyword, field.SearchBarProps{
			Placeholder: m.LibrarySearch(),
		})
		// 定期刷新（简单轮询，当关键字变化时触发搜索）
		if p.keyword != "" && p.keyword != p.lastKeyword {
			p.lastKeyword = p.keyword
			p.search()
		}

		// 类型筛选
		kindOptions := []field.SelectOption{
			{Value: "", Label: m.LibraryAll()},
			{Value: "video", Label: m.LibraryVideo()},
			{Value: "audio", Label: m.LibraryAudio()},
		}
		field.Select(c, &p.kind, field.SelectProps{
			Options: kindOptions,
		})
		if p.kind != p.lastKind {
			p.lastKind = p.kind
			p.search()
		}

		// 排序
		sortOptions := []field.SelectOption{
			{Value: "title", Label: m.LibrarySortTitle()},
			{Value: "duration", Label: m.LibrarySortDuration()},
			{Value: "added_at", Label: m.LibrarySortAdded()},
		}
		field.Select(c, &p.sortBy, field.SelectProps{
			Options: sortOptions,
		})
		if p.sortBy != p.lastSortBy {
			p.lastSortBy = p.sortBy
			p.search()
		}

		// 排序方向
		sortDir := "↑"
		if p.sortDesc {
			sortDir = "↓"
		}
		if action.Button(c, sortDir, action.ButtonProps{}).Clicked() {
			p.sortDesc = !p.sortDesc
			p.search()
		}
	})
}

// 上一次的搜索条件（用于轮询检测变化）。
var (
	lastKeyword string
	lastKind    string
	lastSortBy  string
)

// renderGrid 渲染封面墙。
func (p *Page) renderGrid(c *ui.Context, tk *theme.Tokens) {
	// 简化实现：使用 Column 垂直排列卡片
	ui.Column(c).Gap(16).Children(func() {
		for _, item := range p.items {
			p.renderCard(c, item, tk)
		}
	})
}

// renderCard 渲染封面卡片。
func (p *Page) renderCard(c *ui.Context, item media.MediaItem, tk *theme.Tokens) {
	ui.Column(c).Gap(8).Children(func() {
		// 封面（简化：显示占位色块）
		cover := ui.Box(c).Size(200, 200).Radius(8).Background(tk.FillTertiary)
		// TODO: 加载并显示封面图片（需要 lobe-mygo 支持图片组件）

		// 标题
		ui.Text(c, item.Title).FontSize(14).FontWeight(500).MaxLines(1)

		// 副标题（艺术家或时长）
		subtitle := ""
		if item.Artist != nil && *item.Artist != "" {
			subtitle = *item.Artist
		} else if item.Duration > 0 {
			subtitle = formatDuration(item.Duration)
		}
		if subtitle != "" {
			ui.Text(c, subtitle).FontSize(12).TextColor(tk.TextSecondary).MaxLines(1)
		}

		// 点击打开详情
		if cover.Clicked() {
			p.detail.Open(item)
		}
	})
}

// renderSkeleton 渲染骨架屏。
func (p *Page) renderSkeleton(c *ui.Context, tk *theme.Tokens) {
	ui.Column(c).Gap(16).Children(func() {
		for i := 0; i < 8; i++ {
			display.Skeleton(c, display.SkeletonProps{
				Width:  200,
				Height: 200,
			})
		}
	})
}

// renderEmpty 渲染空态。
func (p *Page) renderEmpty(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Fill().Center().Gap(16).Children(func() {
		display.Empty(c, display.EmptyProps{
			Icon:        lucide.FolderOpen(),
			Title:       m.LibraryEmpty(),
			Description: m.LibraryAddFolder(),
		})
		if action.Button(c, m.LibraryAddFolder(), action.ButtonProps{Variant: action.Primary}).Clicked() {
			p.addFolder(c)
		}
	})
}

// search 执行搜索。
func (p *Page) search() {
	p.loading = true
	defer func() { p.loading = false }()

	query := media.SearchQuery{
		Keyword:  p.keyword,
		Kind:     media.Kind(p.kind),
		SortBy:   p.sortBy,
		SortDesc: p.sortDesc,
		Limit:    100,
	}

	items, total, err := p.libSvc.Search(context.Background(), query)
	if err != nil {
		return
	}
	p.items = items
	p.total = total
}

// play 播放媒体。
func (p *Page) play(item media.MediaItem) {
	track := playback.Track{
		Source: media.Source{
			URL:  item.Path,
			Kind: item.Kind,
		},
		Title: item.Title,
	}
	p.playSvc.PlayTrack(context.Background(), track)
}

// addFolder 添加目录。
func (p *Page) addFolder(c *ui.Context) {
	// TODO: 打开目录选择对话框
	// 当前简化：提示用户
}

// formatDuration 格式化时长。
func formatDuration(d interface{ Seconds() float64 }) string {
	sec := d.Seconds()
	min := int(sec) / 60
	sec = sec - float64(min*60)
	return fmt.Sprintf("%d:%02.0f", min, sec)
}

// formatDurationSec 格式化时长（秒）。
func formatDurationSec(sec float64) string {
	m := int(sec) / 60
	s := int(sec) % 60
	return fmt.Sprintf("%d:%02d", m, s)
}

// formatSize 格式化文件大小。
func formatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// extractTitle 从路径提取标题。
func extractTitle(path string) string {
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext)
}

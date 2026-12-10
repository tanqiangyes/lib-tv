package iptv

import (
	"context"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// BrowsePage 直播源浏览页（FR-4）。
type BrowsePage struct {
	iptvSvc     *service.IPTVService
	groups      []media.ChannelGroup
	channels    []media.Channel
	keyword     string
	groupID     int64
	importing   bool
	lastKeyword string
}

// NewBrowsePage 创建直播源浏览页。
func NewBrowsePage(iptvSvc *service.IPTVService) *BrowsePage {
	return &BrowsePage{iptvSvc: iptvSvc}
}

// View 渲染页面。
func (p *BrowsePage) View(c *ui.Context) {
	tk := theme.TokensOf(c)
	m := locales.In(c.Locale())

	// 加载分组和频道
	p.load()

	ui.Row(c).Fill().Gap(16).Padding(16).Children(func() {
		// 左侧分组列表
		p.renderGroups(c, m, tk)
		// 右侧频道列表
		p.renderChannels(c, m, tk)
	})
}

// load 加载分组和频道。
func (p *BrowsePage) load() {
	ctx := context.Background()
	groups, err := p.iptvSvc.Groups(ctx)
	if err == nil {
		p.groups = groups
	}
	if p.groupID > 0 {
		channels, err := p.iptvSvc.Channels(ctx, p.groupID)
		if err == nil {
			p.channels = channels
		}
	} else if p.keyword != "" {
		channels, err := p.iptvSvc.Search(ctx, p.keyword)
		if err == nil {
			p.channels = channels
		}
	} else {
		channels, err := p.iptvSvc.Channels(ctx, 0)
		if err == nil {
			p.channels = channels
		}
	}
}

// renderGroups 渲染分组列表。
func (p *BrowsePage) renderGroups(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Shrink(0).Width(200).Gap(8).Children(func() {
		// 标题和导入按钮
		ui.Row(c).Gap(8).Children(func() {
			ui.Text(c, "分组").FontSize(16).FontWeight(600)
			if action.Button(c, m.IptvImport(), action.ButtonProps{Size: theme.Small}).Clicked() {
				p.importFile(c)
			}
		})

		// 全部分组
		if action.Button(c, m.IptvAll(), action.ButtonProps{Variant: action.Text}).Clicked() {
			p.groupID = 0
			p.load()
		}

		// 分组列表
		for _, group := range p.groups {
			row := ui.Row(c).Padding(8).Radius(4).Gap(8).Children(func() {
				ui.Text(c, group.Name).FontSize(14).MaxLines(1)
			})
			if row.Clicked() {
				p.groupID = group.ID
				p.load()
			}
			if p.groupID == group.ID {
				row.Background(tk.FillTertiary)
			}
		}
	})
}

// renderChannels 渲染频道列表。
func (p *BrowsePage) renderChannels(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Grow(1).Gap(8).Children(func() {
		// 搜索框
		field.SearchBar(c, &p.keyword, field.SearchBarProps{
			Placeholder: m.IptvSearch(),
		})
		// 定期刷新（简单轮询，当关键字变化时触发搜索）
		if p.keyword != p.lastKeyword {
			p.lastKeyword = p.keyword
			p.load()
		}

		// 频道列表
		if len(p.channels) == 0 {
			p.renderEmpty(c, m, tk)
		} else {
			ui.Column(c).Gap(8).Children(func() {
				for i, ch := range p.channels {
					p.renderChannelCard(c, i, ch, m, tk)
				}
			})
		}
	})
}

// renderChannelCard 渲染频道卡片。
func (p *BrowsePage) renderChannelCard(c *ui.Context, idx int, ch media.Channel, m locales.Messages, tk *theme.Tokens) {
	row := ui.Row(c).Padding(12).Radius(8).Background(tk.BgContainer).Gap(12).Children(func() {
		// Logo 占位
		ui.Box(c).Size(40, 40).Radius(4).Background(tk.FillTertiary)

		// 名称和 URL
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Text(c, ch.Name).FontSize(14).FontWeight(500).MaxLines(1)
			ui.Text(c, ch.URL).FontSize(12).TextColor(tk.TextSecondary).MaxLines(1)
		})

		// 收藏按钮（星标）
		starIcon := lucide.Star()
		starTip := m.IptvStar()
		if ch.IsFavorite {
			starTip = "取消" + starTip
		}
		if action.ActionIcon(c, starIcon, action.ActionIconProps{Size: theme.Small, Title: starTip}).Clicked() {
			p.toggleFavorite(ch)
		}

		// 播放按钮
		if action.Button(c, "播放", action.ButtonProps{Variant: action.Filled, Size: theme.Small}).Clicked() {
			p.play(ch)
		}

		// 换源按钮（有备用地址时显示）
		if len(ch.AltURLs) > 0 {
			if action.Button(c, m.IptvSwitchSource(), action.ButtonProps{Size: theme.Small}).Clicked() {
				p.switchSource(ch)
			}
		}
	})

	if row.Clicked() {
		p.play(ch)
	}
}

// renderEmpty 渲染空态。
func (p *BrowsePage) renderEmpty(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Fill().Center().Gap(16).Children(func() {
		display.Empty(c, display.EmptyProps{
			Icon:        lucide.Tv(),
			Title:       m.IptvNoChannels(),
			Description: m.IptvSelectFile(),
		})
		if action.Button(c, m.IptvSelectFile(), action.ButtonProps{Variant: action.Primary}).Clicked() {
			p.importFile(c)
		}
	})
}

// importFile 导入 M3U 文件。
func (p *BrowsePage) importFile(c *ui.Context) {
	if p.importing {
		return
	}
	p.importing = true
	defer func() { p.importing = false }()

	// TODO: 打开文件对话框选择 M3U 文件
	// 当前简化：提示用户
}

// play 播放频道。
func (p *BrowsePage) play(ch media.Channel) {
	_ = p.iptvSvc.Play(context.Background(), ch)
}

// toggleFavorite 切换频道收藏。
func (p *BrowsePage) toggleFavorite(ch media.Channel) {
	_, _ = p.iptvSvc.ToggleFavorite(context.Background(), ch.ID)
}

// switchSource 换源（轮换备用地址）。
func (p *BrowsePage) switchSource(ch media.Channel) {
	_ = p.iptvSvc.SwitchSource(context.Background(), ch)
}

package playlist

import (
	"context"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/playlist"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// Page 播放列表页面。
type Page struct {
	playlistSvc     *service.PlaybackService
	playlistRepoSvc *service.PlaylistService

	playlists   []playlist.Playlist
	newModal    bool
	renameModal bool
	deleteModal bool
	renameID    int64
	newName     string
	renameName  string
}

// NewPage 创建播放列表页面。
func NewPage(playlistSvc *service.PlaybackService, playlistRepoSvc *service.PlaylistService) *Page {
	return &Page{
		playlistSvc:     playlistSvc,
		playlistRepoSvc: playlistRepoSvc,
	}
}

// View 渲染页面。
func (p *Page) View(c *ui.Context) {
	tk := theme.TokensOf(c)
	m := locales.In(c.Locale())

	// 加载播放列表
	p.load()

	ui.Column(c).Fill().Gap(16).Padding(16).Children(func() {
		// 标题和新建按钮
		ui.Row(c).Gap(16).Children(func() {
			ui.Text(c, "播放列表").FontSize(20).FontWeight(600)
			if action.Button(c, m.PlaylistNew(), action.ButtonProps{Variant: action.Primary}).Clicked() {
				p.newModal = true
			}
		})

		// 内容区
		if len(p.playlists) == 0 {
			p.renderEmpty(c, m, tk)
		} else {
			p.renderList(c, m, tk)
		}
	})

	// 弹窗
	p.renderModals(c, m, tk)
}

// load 加载播放列表。
func (p *Page) load() {
	// TODO: 需要在 PlaylistService 中添加 List 方法
	// 当前简化：显示空列表
}

// renderList 渲染播放列表。
func (p *Page) renderList(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Gap(8).Children(func() {
		for _, pl := range p.playlists {
			p.renderItem(c, pl, m, tk)
		}
	})
}

// renderItem 渲染播放列表条目。
func (p *Page) renderItem(c *ui.Context, pl playlist.Playlist, m locales.Messages, tk *theme.Tokens) {
	row := ui.Row(c).Padding(12).Radius(8).Background(tk.BgContainer).Gap(12).Children(func() {
		// 图标
		ui.Box(c).Size(40, 40).Radius(4).Background(tk.FillTertiary)

		// 名称
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Text(c, pl.Name).FontSize(14).FontWeight(500).MaxLines(1)
		})

		// 操作按钮
		ui.Row(c).Gap(8).Children(func() {
			if action.ActionIcon(c, lucide.Pencil(), action.ActionIconProps{Size: theme.Small, Title: m.PlaylistRename()}).Clicked() {
				p.renameID = pl.ID
				p.renameName = pl.Name
				p.renameModal = true
			}
			if action.ActionIcon(c, lucide.Trash2(), action.ActionIconProps{Size: theme.Small, Title: m.PlaylistDelete()}).Clicked() {
				p.deleteModal = true
				p.renameID = pl.ID
			}
		})
	})
	_ = row
}

// renderEmpty 渲染空态。
func (p *Page) renderEmpty(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Fill().Center().Gap(16).Children(func() {
		display.Empty(c, display.EmptyProps{
			Icon:        lucide.ListMusic(),
			Title:       m.PlaylistEmpty(),
			Description: m.PlaylistAddTo(),
		})
		if action.Button(c, m.PlaylistNew(), action.ButtonProps{Variant: action.Primary}).Clicked() {
			p.newModal = true
		}
	})
}

// renderModals 渲染弹窗。
func (p *Page) renderModals(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	// 新建播放列表弹窗
	if p.newModal {
		feedback.Modal(c, &p.newModal, feedback.ModalProps{
			Title: m.PlaylistNew(),
		}, func() {
			ui.Column(c).Gap(16).Children(func() {
				field.Input(c, &p.newName, field.InputProps{Placeholder: "名称"})
				ui.Row(c).Gap(8).Children(func() {
					if action.Button(c, "确定", action.ButtonProps{Variant: action.Primary}).Clicked() {
						p.confirmCreate()
					}
					if action.Button(c, "取消", action.ButtonProps{}).Clicked() {
						p.newModal = false
					}
				})
			})
		})
	}

	// 重命名弹窗
	if p.renameModal {
		feedback.Modal(c, &p.renameModal, feedback.ModalProps{
			Title: m.PlaylistRename(),
		}, func() {
			ui.Column(c).Gap(16).Children(func() {
				field.Input(c, &p.renameName, field.InputProps{Placeholder: "名称"})
				ui.Row(c).Gap(8).Children(func() {
					if action.Button(c, "确定", action.ButtonProps{Variant: action.Primary}).Clicked() {
						p.confirmRename()
					}
					if action.Button(c, "取消", action.ButtonProps{}).Clicked() {
						p.renameModal = false
					}
				})
			})
		})
	}

	// 删除确认弹窗
	if p.deleteModal {
		feedback.Modal(c, &p.deleteModal, feedback.ModalProps{
			Title: m.PlaylistDelete(),
		}, func() {
			ui.Column(c).Gap(16).Children(func() {
				ui.Text(c, m.PlaylistConfirmDelete())
				ui.Row(c).Gap(8).Children(func() {
					if action.Button(c, "确定", action.ButtonProps{Variant: action.Primary}).Clicked() {
						p.confirmDelete()
					}
					if action.Button(c, "取消", action.ButtonProps{}).Clicked() {
						p.deleteModal = false
					}
				})
			})
		})
	}
}

// confirmCreate 确认创建播放列表。
func (p *Page) confirmCreate() {
	_, err := p.playlistRepoSvc.Create(context.Background(), p.newName)
	if err == nil {
		p.newModal = false
		p.newName = ""
		p.load()
	}
}

// confirmRename 确认重命名播放列表。
func (p *Page) confirmRename() {
	if err := p.playlistRepoSvc.Rename(context.Background(), p.renameID, p.renameName); err == nil {
		p.renameModal = false
		p.load()
	}
}

// confirmDelete 确认删除播放列表。
func (p *Page) confirmDelete() {
	if err := p.playlistRepoSvc.Delete(context.Background(), p.renameID); err == nil {
		p.deleteModal = false
		p.load()
	}
}

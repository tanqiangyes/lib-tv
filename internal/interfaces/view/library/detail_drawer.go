package library

import (
	"context"
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// DetailDrawer 详情抽屉组件。
type DetailDrawer struct {
	libSvc  *service.LibraryService
	playSvc *service.PlaybackService
	open    bool
	item    media.MediaItem
	edit    bool
	title   string
	artist  string
	album   string
}

// NewDetailDrawer 创建详情抽屉。
func NewDetailDrawer(libSvc *service.LibraryService, playSvc *service.PlaybackService) *DetailDrawer {
	return &DetailDrawer{libSvc: libSvc, playSvc: playSvc}
}

// Open 打开详情抽屉。
func (d *DetailDrawer) Open(item media.MediaItem) {
	d.open = true
	d.item = item
	d.edit = false
	d.title = item.Title
	if item.Artist != nil {
		d.artist = *item.Artist
	}
	if item.Album != nil {
		d.album = *item.Album
	}
}

// Close 关闭详情抽屉。
func (d *DetailDrawer) Close() {
	d.open = false
}

// View 渲染详情抽屉。
func (d *DetailDrawer) View(c *ui.Context) {
	if !d.open {
		return
	}

	tk := theme.TokensOf(c)
	m := locales.In(c.Locale())

	feedback.Drawer(c, &d.open, feedback.DrawerProps{
		Placement: feedback.Right,
		Title:     m.DetailTitle(),
		Size:      400,
	}, func() {
		ui.Column(c).Gap(16).Padding(16).Children(func() {
			// 封面（简化：占位）
			ui.Box(c).Size(200, 200).Radius(8).Background(tk.FillTertiary)

			// 编辑模式切换
			if d.edit {
				d.renderEdit(c, m, tk)
			} else {
				d.renderView(c, m, tk)
			}
		})
	})
}

// renderView 渲染查看模式（只读）。
func (d *DetailDrawer) renderView(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Gap(12).Children(func() {
		// 标题
		ui.Text(c, d.item.Title).FontSize(18).FontWeight(600)

		// 技术信息
		d.renderField(c, m.DetailDuration(), formatDuration(d.item.Duration))
		if d.item.Width > 0 && d.item.Height > 0 {
			d.renderField(c, m.DetailResolution(), fmt.Sprintf("%dx%d", d.item.Width, d.item.Height))
		} else {
			d.renderField(c, m.DetailResolution(), "—")
		}
		if d.item.VideoCodec != "" {
			d.renderField(c, m.DetailVideoCodec(), d.item.VideoCodec)
		} else {
			d.renderField(c, m.DetailVideoCodec(), "—")
		}
		if d.item.AudioCodec != "" {
			d.renderField(c, m.DetailAudioCodec(), d.item.AudioCodec)
		} else {
			d.renderField(c, m.DetailAudioCodec(), "—")
		}
		if d.item.BitrateKbps > 0 {
			d.renderField(c, m.DetailBitrate(), fmt.Sprintf("%d kbps", d.item.BitrateKbps))
		} else {
			d.renderField(c, m.DetailBitrate(), "—")
		}
		if d.item.SampleRateHz > 0 {
			d.renderField(c, m.DetailSampleRate(), fmt.Sprintf("%d Hz", d.item.SampleRateHz))
		} else {
			d.renderField(c, m.DetailSampleRate(), "—")
		}
		d.renderField(c, m.DetailPath(), d.item.Path)

		// 标签信息
		if d.item.Artist != nil && *d.item.Artist != "" {
			d.renderField(c, m.DetailArtist(), *d.item.Artist)
		} else {
			d.renderField(c, m.DetailArtist(), "—")
		}
		if d.item.Album != nil && *d.item.Album != "" {
			d.renderField(c, m.DetailAlbum(), *d.item.Album)
		} else {
			d.renderField(c, m.DetailAlbum(), "—")
		}

		// 按钮组
		ui.Row(c).Gap(8).Children(func() {
			if action.Button(c, m.DetailEdit(), action.ButtonProps{Variant: action.Primary}).Clicked() {
				d.edit = true
			}
			if action.Button(c, m.DetailPlay(), action.ButtonProps{Variant: action.Filled}).Clicked() {
				d.play()
			}
		})
	})
}

// renderEdit 渲染编辑模式。
func (d *DetailDrawer) renderEdit(c *ui.Context, m locales.Messages, tk *theme.Tokens) {
	ui.Column(c).Gap(12).Children(func() {
		// 标题编辑
		ui.Text(c, m.DetailTagEdit()).FontSize(16).FontWeight(600)
		field.Input(c, &d.title, field.InputProps{})

		// 艺术家编辑
		field.Input(c, &d.artist, field.InputProps{})

		// 专辑编辑
		field.Input(c, &d.album, field.InputProps{})

		// 按钮组
		ui.Row(c).Gap(8).Children(func() {
			if action.Button(c, m.DetailSave(), action.ButtonProps{Variant: action.Primary}).Clicked() {
				d.save()
			}
			if action.Button(c, m.DetailCancel(), action.ButtonProps{}).Clicked() {
				d.edit = false
				// 恢复原始值
				d.title = d.item.Title
				if d.item.Artist != nil {
					d.artist = *d.item.Artist
				}
				if d.item.Album != nil {
					d.album = *d.item.Album
				}
			}
		})
	})
}

// renderField 渲染字段（标签 + 值）。
func (d *DetailDrawer) renderField(c *ui.Context, label, value string) {
	ui.Row(c).Gap(8).Children(func() {
		ui.Text(c, label+":").FontSize(12).TextColor(theme.TokensOf(c).TextSecondary).Width(80)
		ui.Text(c, value).FontSize(12).MaxLines(2)
	})
}

// save 保存标签。
func (d *DetailDrawer) save() {
	if err := d.libSvc.UpdateTags(context.Background(), d.item.ID, d.title, d.artist, d.album); err == nil {
		// 更新本地状态
		d.item.Title = d.title
		if d.artist != "" {
			d.item.Artist = &d.artist
		} else {
			d.item.Artist = nil
		}
		if d.album != "" {
			d.item.Album = &d.album
		} else {
			d.item.Album = nil
		}
		d.edit = false
	}
}

// play 播放当前媒体。
func (d *DetailDrawer) play() {
	track := playback.Track{
		Source: media.Source{
			URL:  d.item.Path,
			Kind: d.item.Kind,
		},
		Title: d.item.Title,
	}
	d.playSvc.PlayTrack(context.Background(), track)
	d.Close()
}

// Package settings 提供设置中心页面（#024：语言/主题闭环；后续票扩展分组）。
package settings

import (
	"context"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/form"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/settings"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// values 表单值（本票：语言与主题）。
type values struct {
	Language string
	Theme    string
}

// Page 是设置页：持有表单状态与服务依赖（由 app 层构造并注入）。
type Page struct {
	svc   *service.SettingsService
	form  *form.Form[values]
	prefs values

	// OnThemeChange 主题变更回调（app 层重渲染应用新主题），可为 nil。
	OnThemeChange func(mode string)
}

// NewPage 构造设置页，初始值来自服务快照。
func NewPage(svc *service.SettingsService) *Page {
	snap := svc.Snapshot()
	v := values{Language: snap.Language, Theme: snap.Theme}
	return &Page{svc: svc, form: form.New(v), prefs: v}
}

// View 渲染设置页（外观分组：语言 + 主题，变更即时生效并持久化）。
func (p *Page) View(c *ui.Context) {
	m := locales.In(c.Locale())
	ui.Column(c).AlignItems(ui.Center).Padding(24, 24, 128, 24).Children(func() {
		ui.Column(c).Width(720).MaxWidthPercent(100).Children(func() {
			form.View(c, p.form, form.Props[values]{
				Variant:             form.Filled,
				ItemMinWidth:        240,
				ItemMinWidthPercent: 40,
				Gap:                 36,
				ChangeDebounce:      300 * time.Millisecond,
				OnValuesChange:      p.apply,
			}, func() {
				form.Group(c, p.form, form.GroupProps{Title: m.SettingsAppearance()}, func() {
					form.Field(c, p.form, form.FieldProps{
						Name: "language", Label: m.SettingsLanguage(), Value: p.form.Values.Language,
					}, func() {
						ui.Column(c).AlignSelf(ui.Stretch).AlignItems(ui.Stretch).Children(func() {
							field.Select(c, &p.form.Values.Language, field.SelectProps{Options: p.languageOptions(m)})
						})
					})
					form.Field(c, p.form, form.FieldProps{
						Name: "theme", Label: m.SettingsTheme(), Value: p.form.Values.Theme,
					}, func() {
						ui.Column(c).AlignSelf(ui.Stretch).AlignItems(ui.Stretch).Children(func() {
							field.Select(c, &p.form.Values.Theme, field.SelectProps{Options: p.themeOptions(m)})
						})
					})
				})
			})
		})
	})
}

// languageOptions 语言选项：跟随系统 + 四语言（选项名用语言自称，i18n.Autonym）。
func (p *Page) languageOptions(m locales.Messages) []field.SelectOption {
	opts := []field.SelectOption{{Value: "follow", Label: m.SettingsLanguageFollow()}}
	for _, tag := range settings.Languages[1:] {
		opts = append(opts, field.SelectOption{Value: tag, Label: i18n.Autonym(tag)})
	}
	return opts
}

// themeOptions 主题选项：跟随系统 / 浅色 / 深色。
func (p *Page) themeOptions(m locales.Messages) []field.SelectOption {
	return []field.SelectOption{
		{Value: "follow", Label: m.SettingsThemeFollow()},
		{Value: "light", Label: m.SettingsThemeLight()},
		{Value: "dark", Label: m.SettingsThemeDark()},
	}
}

// apply 应用表单变更：持久化成功后即时生效。
func (p *Page) apply(v values) {
	ctx := context.Background()
	if v.Language != p.prefs.Language {
		if err := p.svc.SetLanguage(ctx, v.Language); err != nil {
			return
		}
		p.prefs.Language = v.Language
		if v.Language == "follow" {
			mygo.App.SetLocale("") // 恢复跟随系统
		} else {
			mygo.App.SetLocale(v.Language)
		}
	}
	if v.Theme != p.prefs.Theme {
		if err := p.svc.SetTheme(ctx, v.Theme); err != nil {
			return
		}
		p.prefs.Theme = v.Theme
		if p.OnThemeChange != nil {
			p.OnThemeChange(v.Theme)
		}
	}
}

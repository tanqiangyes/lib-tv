// Package settings 提供设置中心页面（#024：语言/主题闭环；后续票扩展分组）。
package settings

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/form"
	"github.com/tanqiangyes/lib-tv/internal/application/service"
	"github.com/tanqiangyes/lib-tv/internal/domain/settings"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// values 表单值（本票：语言与主题）。
type values struct {
	Language     string
	Theme        string
	DefaultSpeed string
	Resume       bool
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
	v := values{
		Language:     snap.Language,
		Theme:        snap.Theme,
		DefaultSpeed: speedKey(snap.DefaultSpeed),
		Resume:       snap.ResumeEnabled,
	}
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
				// 外观分组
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

				// 播放分组
				form.Group(c, p.form, form.GroupProps{Title: m.SettingsPlayback()}, func() {
					form.Field(c, p.form, form.FieldProps{
						Name: "default_speed", Label: m.SettingsDefaultSpeed(), Value: p.form.Values.DefaultSpeed,
					}, func() {
						ui.Column(c).AlignSelf(ui.Stretch).AlignItems(ui.Stretch).Children(func() {
							field.Select(c, &p.form.Values.DefaultSpeed, field.SelectProps{Options: p.speedOptions()})
						})
					})
					form.Field(c, p.form, form.FieldProps{
						Name: "resume", Label: m.SettingsResume(), Value: p.form.Values.Resume,
					}, func() {
						choice.Switch(c, &p.form.Values.Resume, choice.SwitchProps{})
					})
				})

				// 关于分组
				form.Group(c, p.form, form.GroupProps{Title: m.SettingsAbout()}, func() {
					form.Field(c, p.form, form.FieldProps{
						Name: "version", Label: m.SettingsVersion(), Value: "1.0.0",
					}, func() {
						ui.Text(c, "LibTV v1.0.0")
					})
					form.Field(c, p.form, form.FieldProps{
						Name: "license", Label: m.SettingsLicense(), Value: "LGPL-2.1+",
					}, func() {
						ui.Text(c, "libmpv: LGPL-2.1+ (dynamic linking)")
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
	if v.DefaultSpeed != p.prefs.DefaultSpeed {
		if speed, err := strconv.ParseFloat(v.DefaultSpeed, 64); err == nil {
			if err := p.svc.SetDefaultSpeed(ctx, speed); err == nil {
				p.prefs.DefaultSpeed = v.DefaultSpeed
			}
		}
	}
	if v.Resume != p.prefs.Resume {
		if err := p.svc.SetResumeEnabled(ctx, v.Resume); err == nil {
			p.prefs.Resume = v.Resume
		}
	}
}

// speedOptions 倍速档位选项。
func (p *Page) speedOptions() []field.SelectOption {
	opts := make([]field.SelectOption, 0, len(settings.Speeds))
	for _, v := range settings.Speeds {
		opts = append(opts, field.SelectOption{Value: speedKey(v), Label: speedLabel(v)})
	}
	return opts
}

// speedKey 倍速键。
func speedKey(v float64) string {
	return fmt.Sprintf("%v", v)
}

// speedLabel 倍速标签。
func speedLabel(v float64) string {
	return fmt.Sprintf("%s×", strconv.FormatFloat(v, 'f', -1, 64))
}

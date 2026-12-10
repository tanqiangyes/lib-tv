// Package components 提供可复用视图组件：Result 页、长任务进度、封面卡等。
package components

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// ResultType Result 页类型。
type ResultType string

const (
	ResultError   ResultType = "error"
	ResultWarning ResultType = "warning"
	ResultSuccess ResultType = "success"
)

// ResultProps Result 页配置。
type ResultProps struct {
	Type        ResultType
	Title       string
	Description string
	// Actions 恢复引导按钮（标签 → 点击回调）。
	Actions []ResultAction
}

// ResultAction Result 页按钮。
type ResultAction struct {
	Label   string
	OnClick func()
	Primary bool
}

// RenderResult 渲染 Result 页（E-DB-010/E-ENGINE-010 等致命错误场景，FR-27）。
func RenderResult(c *ui.Context, p ResultProps) {
	tk := theme.TokensOf(c)

	// 图标与颜色按类型选择
	var icon *ui.SVG
	var color ui.Color
	switch p.Type {
	case ResultSuccess:
		icon, color = lucide.CircleCheck(), tk.Primary
	case ResultWarning:
		icon, color = lucide.AlertTriangle(), tk.Warning
	default:
		icon, color = lucide.XCircle(), tk.Error
	}

	ui.Column(c).Fill().Center().Gap(24).Children(func() {
		ui.Icon(c, icon).FontSize(48).TextColor(color)
		ui.Text(c, p.Title).FontSize(20).FontWeight(600)
		if p.Description != "" {
			ui.Text(c, p.Description).FontSize(14).TextColor(tk.TextSecondary).MaxLines(3)
		}
		if len(p.Actions) > 0 {
			ui.Row(c).Gap(8).Children(func() {
				for _, act := range p.Actions {
					variant := action.ButtonProps{}
					if act.Primary {
						variant = action.ButtonProps{Variant: action.Primary}
					}
					if action.Button(c, act.Label, variant).Clicked() {
						if act.OnClick != nil {
							act.OnClick()
						}
					}
				}
			})
		}
	})
}

// RenderDBError 渲染数据库错误 Result 页（E-DB-010）。
func RenderDBError(c *ui.Context, onRecover func()) {
	RenderResult(c, ResultProps{
		Type:        ResultError,
		Title:       "数据库错误",
		Description: "媒体库数据库无法打开或已损坏。可以尝试恢复备份文件（libtv.db.bak），或重置数据库。",
		Actions: []ResultAction{
			{Label: "恢复备份", OnClick: onRecover, Primary: true},
		},
	})
}

// RenderEngineError 渲染引擎加载失败 Result 页（E-ENGINE-010）。
func RenderEngineError(c *ui.Context, dllPath string, onRetry func()) {
	RenderResult(c, ResultProps{
		Type:        ResultError,
		Title:       "播放引擎加载失败",
		Description: "无法加载 libmpv-2.dll。请确认该文件位于程序目录（" + dllPath + "）或系统 PATH 中。",
		Actions: []ResultAction{
			{Label: "重试", OnClick: onRetry, Primary: true},
		},
	})
}

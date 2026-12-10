package components

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// ProgressProps 长任务进度组件配置。
type ProgressProps struct {
	// Title 任务标题（如"扫描目录"、"导入直播源"）。
	Title string
	// Done 已完成数。
	Done int
	// Total 总数。
	Total int
	// Detail 详细描述（如"新增 2 更新 1 删除 0"）。
	Detail string
	// Running 任务是否运行中。
	Running bool
	// OnCancel 取消回调（Running=true 时显示取消按钮）。
	OnCancel func()
}

// RenderProgress 渲染长任务进度组件（FR-27：扫描/导入复用，进度可见、可取消）。
func RenderProgress(c *ui.Context, p ProgressProps) {
	tk := theme.TokensOf(c)

	ui.Column(c).Gap(8).Padding(12).Radius(8).Background(tk.BgContainer).Children(func() {
		// 标题行：任务名 + 状态
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, p.Title).FontSize(14).FontWeight(500)
			if p.Running {
				ui.Text(c, "进行中...").FontSize(12).TextColor(tk.TextSecondary)
			} else {
				ui.Text(c, "完成").FontSize(12).TextColor(tk.Primary)
			}
		})

		// 进度条
		var pct float64 = 0
		if p.Total > 0 {
			pct = float64(p.Done) / float64(p.Total) * 100
		}
		var sliderVal = pct
		choice.Slider(c, &sliderVal, choice.SliderProps{Min: 0, Max: 100})
		// 禁用交互（只显示）— Slider 组件通过只读渲染实现
		_ = sliderVal

		// 计数 + 详细
		ui.Row(c).Gap(12).Children(func() {
			ui.Text(c, formatCount(p.Done, p.Total)).FontSize(12).TextColor(tk.TextSecondary)
			if p.Detail != "" {
				ui.Text(c, p.Detail).FontSize(12).TextColor(tk.TextTertiary).MaxLines(1)
			}
		})

		// 取消按钮
		if p.Running && p.OnCancel != nil {
			if action.Button(c, "取消", action.ButtonProps{Size: theme.Small}).Clicked() {
				p.OnCancel()
			}
		}
	})
}

func formatCount(done, total int) string {
	if total == 0 {
		return "0 / 0"
	}
	return itoa(done) + " / " + itoa(total)
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

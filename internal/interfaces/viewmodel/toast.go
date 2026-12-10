// Package viewmodel 提供视图状态与事件转发：全局 Toast 总线、错误映射。
package viewmodel

import (
	"sync"

	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/tanqiangyes/lib-tv/internal/domain/apperr"
	"github.com/tanqiangyes/lib-tv/internal/interfaces/locales"
)

// ToastSeverity Toast 严重级别。
type ToastSeverity string

const (
	ToastInfo    ToastSeverity = "info"
	ToastSuccess ToastSeverity = "success"
	ToastError   ToastSeverity = "error"
)

// ToastMessage 待显示的 Toast 消息。
type ToastMessage struct {
	Severity ToastSeverity
	Text     string // 已本地化的文案
}

// ToFeedbackType 映射为 lobe-mygo feedback.ToastType。
func (t ToastMessage) ToFeedbackType() feedback.ToastType {
	switch t.Severity {
	case ToastSuccess:
		return feedback.ToastSuccess
	case ToastError:
		return feedback.ToastError
	case ToastInfo:
		return feedback.ToastInfo
	default:
		return feedback.ToastDefault
	}
}

// ToastBus 全局 Toast 总线（FR-27）：
//   - PublishError(AppError) → MsgKey 本地化 → 队列；
//   - Root 每帧 Drain 取出并在 ToastHost 显示。
//
// 队列上限 8，满则丢弃最旧（UI 来不及显示不阻塞发布方）。
type ToastBus struct {
	mu     sync.Mutex
	queue  []ToastMessage
	locale func() locales.Messages // 取当前语言文案
}

// 全局单例（Root 挂载 ToastHost，页面/服务均可发布）。
var (
	busOnce sync.Once
	bus     *ToastBus
)

// InitToastBus 初始化全局 Toast 总线（组合根调用，传入语言取词函数）。
func InitToastBus(localeFn func() locales.Messages) {
	busOnce.Do(func() {
		bus = &ToastBus{locale: localeFn}
	})
}

// Bus 获取全局总线（未初始化时返回 nil——发布方需判空）。
func Bus() *ToastBus { return bus }

// PublishInfo 发布信息 Toast。
func (b *ToastBus) PublishInfo(text string) { b.publish(ToastInfo, text) }

// PublishSuccess 发布成功 Toast。
func (b *ToastBus) PublishSuccess(text string) { b.publish(ToastSuccess, text) }

// PublishAppError 发布 AppError（本地化，FR-27：Code 进日志、MsgKey 进 UI）。
func (b *ToastBus) PublishAppError(ae *apperr.AppError) {
	if ae == nil {
		return
	}
	m := b.locale()
	text := translateKey(m, ae.MsgKey)
	b.publish(ToastError, text)
}

// PublishError 发布普通错误（非 AppError，直接展示）。
func (b *ToastBus) PublishError(err error) {
	if err == nil {
		return
	}
	b.publish(ToastError, err.Error())
}

func (b *ToastBus) publish(sev ToastSeverity, text string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.queue = append(b.queue, ToastMessage{Severity: sev, Text: text})
	if len(b.queue) > 8 {
		b.queue = b.queue[1:] // 丢弃最旧
	}
}

// Drain 取出全部待显示消息（Root 每帧调用）。
func (b *ToastBus) Drain() []ToastMessage {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.queue
	b.queue = nil
	return out
}

// translateKey 将 MsgKey 映射为本地化文案（SPEC §6.1 错误码表）。
func translateKey(m locales.Messages, key string) string {
	switch key {
	case "libtv.error.db.migrate":
		return m.ErrorDBMigrate()
	case "libtv.error.engine.init":
		return m.ErrorEngineInit()
	case "libtv.error.engine.unsupported":
		return m.ErrorEngineUnsupported()
	case "libtv.error.src.missing":
		return m.ErrorSrcMissing()
	case "libtv.error.net.timeout":
		return m.ErrorNetTimeout()
	case "libtv.error.net.hls":
		return m.ErrorNetHLS()
	case "libtv.error.iptv.dead":
		return m.ErrorIPTVDead()
	case "libtv.error.scan.folder":
		return m.ErrorScanFolder()
	case "libtv.error.plugin.fail":
		return m.ErrorPluginFail()
	case "libtv.error.plugin.crash":
		return m.ErrorPluginCrash()
	case "libtv.error.hotkey.conflict":
		return m.ErrorHotkeyConflict()
	default:
		return key // 未知键原样返回（开发期可见）
	}
}

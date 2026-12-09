// Package apperr 定义统一错误契约 AppError（SPEC §4.3）。
//
// 双轨语义：
//   - Error() 返回 MsgKey（i18n 键），供 UI 层翻译为用户可见文案；
//   - 日志层使用 Code + Cause（含错误链），禁止静默吞错。
//
// 全量错误码表与 Toast 总线在 #25（007）落地；此处先落基础契约与 DB 域错误。
package apperr

import "fmt"

// AppError 是携带错误码与本地化消息键的应用错误。
type AppError struct {
	Code      string         // 错误码，如 "E-DB-010"
	MsgKey    string         // i18n 消息键，如 "libtv.error.db.migrate"
	Params    map[string]any // 文案插值参数
	Cause     error          // 底层错误（%w 链），仅入日志
	Retryable bool           // 是否可自动重试
}

func (e *AppError) Error() string { return e.MsgKey }

func (e *AppError) Unwrap() error { return e.Cause }

// New 构造 AppError。cause 可为 nil。
func New(code, msgKey string, cause error) *AppError {
	return &AppError{Code: code, MsgKey: msgKey, Cause: cause}
}

// Wrap 在 cause 上附带格式化说明并返回 AppError，保留错误链。
func Wrap(code, msgKey string, cause error, format string, args ...any) *AppError {
	if cause != nil && format != "" {
		cause = fmt.Errorf(format+": %w", append(args, cause)...)
	}
	return &AppError{Code: code, MsgKey: msgKey, Cause: cause}
}

// 数据库域错误码（SPEC §6.1）。
const (
	CodeDBMigrate = "E-DB-010"
	MsgDBMigrate  = "libtv.error.db.migrate"

	CodeScanFolder = "E-SCAN-010"
	MsgScanFolder  = "libtv.error.scan.folder"
)

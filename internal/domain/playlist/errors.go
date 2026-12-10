package playlist

import "errors"

// 错误定义。
var (
	ErrEmptyName   = errors.New("playlist name is empty")
	ErrNameTooLong = errors.New("playlist name exceeds 100 characters")
)

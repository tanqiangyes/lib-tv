//go:build !windows

package playervideo

import "errors"

// videoSurface 非 Windows 平台占位（MVP 仅实现 Windows 子窗口表面）。
type videoSurface struct{}

func newVideoSurface(parent uintptr) (*videoSurface, error) {
	return nil, errors.New("video surface unsupported on this platform")
}

func (s *videoSurface) Handle() uintptr           { return 0 }
func (s *videoSurface) Size() (width, height int) { return 0, 0 }
func (s *videoSurface) MoveTo(x, y, w, h int32)   {}
func (s *videoSurface) Hide()                     {}
func (s *videoSurface) Show()                     {}
func (s *videoSurface) Destroy()                  {}

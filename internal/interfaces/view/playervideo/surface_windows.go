//go:build windows

package playervideo

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Win32 子窗口表面：mpv wid 渲染目标（spike 结论落地，SPEC §11.1）。
// 子窗口覆盖内容区域，底边留出 MyGo 绘制的控制条。

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	procCreateWindowExW = user32.NewProc("CreateWindowExW")
	procDestroyWindow   = user32.NewProc("DestroyWindow")
	procMoveWindow      = user32.NewProc("MoveWindow")
	procGetClientRect   = user32.NewProc("GetClientRect")
	procShowWindow      = user32.NewProc("ShowWindow")
)

type rect struct{ Left, Top, Right, Bottom int32 }

const (
	wsChild   = 0x40000000
	wsVisible = 0x10000000
	swHide    = 0
	swShow    = 5
)

// videoSurface 实现 domain 端口 playback.VideoSurface。
type videoSurface struct {
	hwnd       uintptr // 子窗口句柄（mpv wid 值）
	parentHwnd uintptr // 主窗口句柄（客户区尺寸来源）
}

// newVideoSurface 在父窗口内创建子窗口（STATIC 类，WS_CHILD|WS_VISIBLE）。
func newVideoSurface(parent uintptr) (*videoSurface, error) {
	cls, _ := syscall.UTF16PtrFromString("STATIC")
	name, _ := syscall.UTF16PtrFromString("LibTVVideoSurface")
	hwnd, _, callErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(name)),
		uintptr(wsChild|wsVisible),
		0, 0, 100, 100,
		parent, 0, 0, 0,
	)
	if hwnd == 0 {
		return nil, callErr
	}
	return &videoSurface{hwnd: hwnd, parentHwnd: parent}, nil
}

// Handle 返回子窗口句柄（mpv wid 值）。
func (s *videoSurface) Handle() uintptr { return s.hwnd }

// Size 返回父窗口客户区尺寸。
func (s *videoSurface) Size() (width, height int) {
	r := s.clientRect()
	return int(r.Right - r.Left), int(r.Bottom - r.Top)
}

func (s *videoSurface) clientRect() rect {
	var r rect
	procGetClientRect.Call(s.parentHwnd, uintptr(unsafe.Pointer(&r)))
	return r
}

// MoveTo 将子窗口定位到主窗口客户区坐标 (x,y,w,h)（尺寸变化时才调用）。
func (s *videoSurface) MoveTo(x, y, w, h int32) {
	procMoveWindow.Call(s.hwnd, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 1)
}

func (s *videoSurface) Hide() { procShowWindow.Call(s.hwnd, uintptr(swHide)) }

func (s *videoSurface) Show() { procShowWindow.Call(s.hwnd, uintptr(swShow)) }

func (s *videoSurface) Destroy() {
	if s.hwnd != 0 {
		procDestroyWindow.Call(s.hwnd)
		s.hwnd = 0
	}
}

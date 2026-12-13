//go:build windows

// Package windrop włącza przeciąganie plików na okno programu
// (WM_DROPFILES przez podmianę procedury okna).
package windrop

import (
	"syscall"
	"time"
	"unsafe"
)

const (
	wmDropFiles       = 0x233
	gwlpWndproc       = ^uintptr(3) // GWLP_WNDPROC (-4)
	dragQueryNumFiles = 0xFFFFFFFF
)

var (
	moduser32  = syscall.NewLazyDLL("user32.dll")
	modshell32 = syscall.NewLazyDLL("shell32.dll")

	procFindWindow      = moduser32.NewProc("FindWindowW")
	procSetWindowLong   = moduser32.NewProc("SetWindowLongPtrW")
	procCallWindowProc  = moduser32.NewProc("CallWindowProcW")
	procDragAcceptFiles = modshell32.NewProc("DragAcceptFiles")
	procDragQueryFile   = modshell32.NewProc("DragQueryFileW")
	procDragFinish      = modshell32.NewProc("DragFinish")
)

var (
	oldWndProc uintptr
	filesCh    chan<- []string
)

// Hook czeka na okno o podanym tytule i włącza dla niego drag&drop plików.
// Ścieżki przeciągniętych plików trafiają do kanału ch.
func Hook(windowTitle string, ch chan<- []string) {
	filesCh = ch
	go func() {
		deadline := time.Now().Add(2 * time.Minute)
		for time.Now().Before(deadline) {
			t, _ := syscall.UTF16PtrFromString(windowTitle)
			hwnd, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(t)))
			if hwnd != 0 {
				procDragAcceptFiles.Call(hwnd, 1)
				cb := syscall.NewCallback(wndProc)
				old, _, _ := procSetWindowLong.Call(hwnd, gwlpWndproc, cb)
				oldWndProc = old
				return
			}
			time.Sleep(200 * time.Millisecond)
		}
	}()
}

func wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	if msg == wmDropFiles && wParam != 0 {
		handleDrop(wParam)
		return 0
	}
	ret, _, _ := procCallWindowProc.Call(oldWndProc, hwnd, uintptr(msg), wParam, lParam)
	return ret
}

func handleDrop(hdrop uintptr) {
	n, _, _ := procDragQueryFile.Call(hdrop, dragQueryNumFiles, 0, 0)
	if n == 0 {
		procDragFinish.Call(hdrop)
		return
	}
	var paths []string
	for i := uintptr(0); i < n; i++ {
		length, _, _ := procDragQueryFile.Call(hdrop, i, 0, 0)
		if length == 0 {
			continue
		}
		buf := make([]uint16, length+1)
		procDragQueryFile.Call(hdrop, i, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		paths = append(paths, syscall.UTF16ToString(buf))
	}
	procDragFinish.Call(hdrop)
	if len(paths) == 0 || filesCh == nil {
		return
	}
	select {
	case filesCh <- paths:
	default:
	}
}

//go:build windows

// Package windrop włącza przeciąganie plików na okno programu
// (WM_DROPFILES przez podmianę procedury okna).
package windrop

import (
	"fmt"
	"os"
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

	procFindWindow               = moduser32.NewProc("FindWindowW")
	procSetWindowLong            = moduser32.NewProc("SetWindowLongPtrW")
	procCallWindowProc           = moduser32.NewProc("CallWindowProcW")
	procDefWindowProc            = moduser32.NewProc("DefWindowProcW")
	procGetWindowThreadProcessId = moduser32.NewProc("GetWindowThreadProcessId")
	procDragAcceptFiles          = modshell32.NewProc("DragAcceptFiles")
	procDragQueryFile            = modshell32.NewProc("DragQueryFileW")
	procDragFinish               = modshell32.NewProc("DragFinish")
)

var (
	oldWndProc uintptr
	filesCh    chan<- []string
)

// OnLog, jeśli ustawione, odbiera komunikaty diagnostyczne hooka.
var OnLog func(string)

func logf(format string, args ...interface{}) {
	if OnLog != nil {
		OnLog(fmt.Sprintf(format, args...))
	}
}

// Hook czeka na okno o podanym tytule i włącza dla niego drag&drop plików.
// Ścieżki przeciągniętych plików trafiają do kanału ch.
func Hook(windowTitle string, ch chan<- []string) {
	filesCh = ch
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logf("windrop: panika w hooku: %v", r)
			}
		}()
		deadline := time.Now().Add(2 * time.Minute)
		for time.Now().Before(deadline) {
			t, _ := syscall.UTF16PtrFromString(windowTitle)
			hwnd, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(t)))
			if hwnd == 0 {
				time.Sleep(200 * time.Millisecond)
				continue
			}
			if !sameProcess(hwnd) {
				time.Sleep(200 * time.Millisecond)
				continue
			}
			procDragAcceptFiles.Call(hwnd, 1)
			cb := syscall.NewCallback(wndProc)
			old, _, err := procSetWindowLong.Call(hwnd, gwlpWndproc, cb)
			if old == 0 {
				logf("windrop: SetWindowLongPtrW nie powiodło się (err=%v) – ponawiam", err)
				time.Sleep(200 * time.Millisecond)
				continue
			}
			oldWndProc = old
			logf("windrop: okno podpięte (hwnd=%x, stara procedura=%x)", hwnd, old)
			return
		}
		logf("windrop: nie udało się podpiąć okna w ciągu 2 minut – drag&drop wyłączony")
	}()
}

// sameProcess sprawdza, czy okno należy do naszego procesu
// (FindWindow może trafić na okno w trakcie odtwarzania przez Ebiten).
func sameProcess(hwnd uintptr) bool {
	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid != 0 && pid == uint32(os.Getpid())
}

func wndProc(hwnd uintptr, msg uintptr, wParam, lParam uintptr) uintptr {
	if msg == wmDropFiles && wParam != 0 {
		handleDrop(wParam)
		return 0
	}
	if oldWndProc == 0 {
		ret, _, _ := procDefWindowProc.Call(hwnd, msg, wParam, lParam)
		return ret
	}
	ret, _, _ := procCallWindowProc.Call(oldWndProc, hwnd, msg, wParam, lParam)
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
	logf("windrop: upuszczono %d plików", len(paths))
	select {
	case filesCh <- paths:
	default:
	}
}

//go:build windows

package main

import "syscall"
import "unsafe"

func messageBox(title, text string, isError bool) {
	user32 := syscall.NewLazyDLL("user32.dll")
	mb := user32.NewProc("MessageBoxW")
	flags := uintptr(0)
	if isError {
		flags = 0x10
	}
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	mb.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), flags)
}

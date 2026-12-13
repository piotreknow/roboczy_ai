//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

const menuKey = `HKCU\Software\Classes\SystemFileAssociations\.dxf\shell\PodgladDXF`

func installContextMenu(uninstall bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe = filepath.Clean(exe)

	run := func(args ...string) error {
		out, err := exec.Command("reg", args...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("reg %v: %v: %s", args, err, string(out))
		}
		return nil
	}

	if uninstall {
		if err := run("delete", menuKey, "/f"); err != nil {
			return err
		}
		return nil
	}
	if err := run("add", menuKey, "/ve", "/t", "REG_SZ", "/d", "Podgląd DXF", "/f"); err != nil {
		return err
	}
	if err := run("add", menuKey, "/v", "Icon", "/t", "REG_SZ", "/d", exe, "/f"); err != nil {
		return err
	}
	cmd := fmt.Sprintf(`"%s" "%%1"`, exe)
	return run("add", menuKey+`\command`, "/ve", "/t", "REG_SZ", "/d", cmd, "/f")
}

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

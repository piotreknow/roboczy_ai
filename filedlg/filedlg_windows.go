//go:build windows

// Package filedlg otwiera systemowe okno wyboru plików (comdlg32).
package filedlg

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	ofnAllowMultiSelect = 0x200
	ofnExplorer         = 0x80000
	ofnFileMustExist    = 0x1000
	ofnHideReadOnly     = 0x4
	ofnPathMustExist    = 0x800
)

type openFileName struct {
	LStructSize       uint32
	HwndOwner         uintptr
	HInstance         uintptr
	LPSTRFilter       *uint16
	LPSTRCustomFilter *uint16
	NMaxCustFilter    uint32
	NFilterIndex      uint32
	LPSTRFile         *uint16
	NMaxFile          uint32
	LPSTRFileTitle    *uint16
	NMaxFileTitle     uint32
	LPSTRInitialDir   *uint16
	LPSTRTitle        *uint16
	Flags             uint32
	NFileOffset       uint16
	NFileExtension    uint16
	LPSTRDefExt       *uint16
	LCustData         uintptr
	LPFNHook          uintptr
	LPTemplateName    *uint16
	PVReserved        uintptr
	DWReserved        uint32
	FlagsEx           uint32
}

var (
	modcomdlg32          = syscall.NewLazyDLL("comdlg32.dll")
	procGetOpenFileNameW = modcomdlg32.NewProc("GetOpenFileNameW")
)

// OpenDXF pokazuje dialog wyboru plików DXF (można zaznaczyć kilka).
// Zwraca nil, gdy użytkownik anulował.
func OpenDXF() ([]string, error) {
	filter, _ := syscall.UTF16PtrFromString("Pliki DXF\x00*.dxf;*.DXF\x00Wszystkie pliki\x00*.*\x00\x00")
	title, _ := syscall.UTF16PtrFromString("Wybierz pliki DXF")
	buf := make([]uint16, 32768)

	ofn := &openFileName{
		LStructSize: uint32(unsafe.Sizeof(openFileName{})),
		LPSTRFilter: filter,
		LPSTRFile:   &buf[0],
		NMaxFile:    uint32(len(buf)),
		LPSTRTitle:  title,
		Flags:       ofnAllowMultiSelect | ofnExplorer | ofnFileMustExist | ofnPathMustExist | ofnHideReadOnly,
		LPSTRDefExt: nil,
	}
	if ofn.LStructSize != 152 {
		return nil, fmt.Errorf("nieoczekiwany rozmiar struktury OPENFILENAME: %d", ofn.LStructSize)
	}
	r, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(ofn)))
	if r == 0 {
		return nil, nil
	}
	return parseMultiSelect(buf), nil
}

// parseMultiSelect rozbija bufor: pojedynczy plik to jedna ścieżka,
// wiele plików to ścieżka katalogu + nazwy plików.
func parseMultiSelect(buf []uint16) []string {
	var parts []string
	start := 0
	for i, c := range buf {
		if c == 0 {
			if i > start {
				parts = append(parts, syscall.UTF16ToString(buf[start:i]))
			}
			if i+1 < len(buf) && buf[i+1] == 0 {
				break
			}
			start = i + 1
			if start >= len(buf) {
				break
			}
		}
	}
	if len(parts) == 0 {
		return nil
	}
	if len(parts) == 1 {
		return parts
	}
	dir := parts[0]
	if len(dir) > 0 && dir[len(dir)-1] != '\\' {
		dir += "\\"
	}
	var out []string
	for _, p := range parts[1:] {
		out = append(out, dir+p)
	}
	return out
}

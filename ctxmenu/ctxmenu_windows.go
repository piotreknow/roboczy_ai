//go:build windows

// Package ctxmenu dodaje/usuwa pozycję „Podgląd DXF” w menu kontekstowym
// plików .dxf w Eksploratorze Windows (rejestr użytkownika HKCU).
package ctxmenu

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const menuKey = `HKCU\Software\Classes\SystemFileAssociations\.dxf\shell\PodgladDXF`

func run(args ...string) error {
	out, err := exec.Command("reg", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("reg %v: %v: %s", args, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func exePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Clean(exe), nil
}

func Install() error {
	exe, err := exePath()
	if err != nil {
		return err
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

func Uninstall() error {
	out, err := exec.Command("reg", "delete", menuKey, "/f").CombinedOutput()
	if err != nil && strings.Contains(strings.ToLower(string(out)), "unable to find") {
		return nil
	}
	return err
}

// Installed sprawdza, czy wpis menu kontekstowego (z komendą) już istnieje.
func Installed() (bool, error) {
	out, err := exec.Command("reg", "query", menuKey+`\command`, "/ve").CombinedOutput()
	if err != nil {
		if strings.Contains(strings.ToLower(string(out)), "unable to find") {
			return false, nil
		}
		return false, nil
	}
	return true, nil
}

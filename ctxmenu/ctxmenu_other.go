//go:build !windows

package ctxmenu

import "fmt"

func Install() error {
	return fmt.Errorf("instalacja menu kontekstowego działa tylko w systemie Windows")
}

func Uninstall() error {
	return fmt.Errorf("instalacja menu kontekstowego działa tylko w systemie Windows")
}

func Installed() (bool, error) { return false, nil }

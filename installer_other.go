//go:build !windows

package main

import "fmt"

func installContextMenu(uninstall bool) error {
	return fmt.Errorf("instalacja menu kontekstowego działa tylko w systemie Windows")
}

func messageBox(title, text string, isError bool) {
	fmt.Printf("%s: %s\n", title, text)
}

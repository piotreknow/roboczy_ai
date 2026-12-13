//go:build !windows

// Package windrop: przeciąganie plików działa tylko w systemie Windows.
package windrop

func Hook(windowTitle string, ch chan<- []string) {}

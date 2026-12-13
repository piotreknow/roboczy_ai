//go:build !windows

// Package windrop: przeciąganie plików działa tylko w systemie Windows.
package windrop

// OnLog – nieużywane poza Windows.
var OnLog func(string)

func Hook(windowTitle string, ch chan<- []string) {}

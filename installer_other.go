//go:build !windows

package main

import "fmt"

func messageBox(title, text string, isError bool) {
	fmt.Printf("%s: %s\n", title, text)
}

//go:build !windows

package filedlg

import "fmt"

func OpenDXF() ([]string, error) {
	return nil, fmt.Errorf("okno wyboru plików działa tylko w systemie Windows")
}

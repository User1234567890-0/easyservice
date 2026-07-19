//go:build !windows

package easyservice

import "fmt"

// RunAsAdmin is currently available only on Windows.
func RunAsAdmin(command string) error {
	return fmt.Errorf(
		"RunAsAdmin is currently supported only on Windows",
	)
}
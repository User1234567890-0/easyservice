//go:build windows

package easyservice

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	shell32          = syscall.NewLazyDLL("shell32.dll")
	shellExecuteProc = shell32.NewProc("ShellExecuteW")
)

// RunAsAdmin runs a Command Prompt command with administrator permission.
//
// Windows will display a UAC confirmation prompt.
func RunAsAdmin(command string) error {
	if command == "" {
		return fmt.Errorf("admin command cannot be empty")
	}

	verb, err := syscall.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}

	program, err := syscall.UTF16PtrFromString("cmd.exe")
	if err != nil {
		return err
	}

	arguments, err := syscall.UTF16PtrFromString("/C " + command)
	if err != nil {
		return err
	}

	result, _, callErr := shellExecuteProc.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(program)),
		uintptr(unsafe.Pointer(arguments)),
		0,
		1,
	)

	// ShellExecuteW returns a value greater than 32 on success.
	if result <= 32 {
		return fmt.Errorf(
			"could not start administrator command: %v",
			callErr,
		)
	}

	return nil
}

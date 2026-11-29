//go:build windows

package git

import "syscall"

// createNoWindow keeps each git.exe call from flashing a console window,
// since Hiedra itself is a GUI application without one.
const createNoWindow = 0x08000000

func sysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}

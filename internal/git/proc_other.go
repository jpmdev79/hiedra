//go:build !(linux || darwin)

package git

import "syscall"

func sysProcAttr() *syscall.SysProcAttr { return nil }

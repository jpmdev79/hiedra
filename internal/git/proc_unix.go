//go:build linux || darwin

package git

import "syscall"

// sysProcAttr runs git in its own session without a controlling terminal,
// so ssh or credential prompts fail fast instead of waiting on a tty nobody
// is looking at.
func sysProcAttr() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setsid: true} }

//go:build !((linux || darwin) && !dev && !bindings)

package main

// detach is a no-op under `wails dev`, binding generation and on Windows,
// where a GUI binary doesn't hold the console anyway.
func detach([]string) (bool, error) { return false, nil }

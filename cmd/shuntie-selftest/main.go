//go:build windows

package main

import (
	"fmt"
	"os"
	"runtime"

	"shuntie/internal/selfcheck"
)

func main() {
	// Must lock before creating the listener HWND or pumping messages.
	runtime.LockOSThread()
	if err := selfcheck.Run(os.Stdout, selfcheck.Options{}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

//go:build windows

package host

import (
	"fmt"
	"os"
	"runtime"

	"golang.org/x/sys/windows"
	"shuntie/internal/config"
	"shuntie/internal/selfcheck"
	"shuntie/internal/winclip"
)

func selfTestRequested() bool {
	for _, a := range os.Args[1:] {
		if a == "--selftest" {
			return true
		}
	}
	return false
}

// RunSelfTest runs the shared clipboard listen/read probe.
// When notifyGUI is true (ShunTie.exe --selftest), a MessageBox shows PASS/FAIL
// because the process is a windowsgui subsystem binary with no console.
func RunSelfTest(notifyGUI bool) error {
	runtime.LockOSThread()
	err := selfcheck.Run(os.Stdout, selfcheck.Options{})
	if !notifyGUI {
		return err
	}
	logPath := winclip.DefaultSelfTestLogPath()
	title := config.AppName + " 自检"
	if err != nil {
		windows.MessageBox(0,
			utf16Ptr(fmt.Sprintf("瞬贴自检失败。\n\n%s\n\n详细步骤已写入：\n%s", err.Error(), logPath)),
			utf16Ptr(title),
			windows.MB_OK|windows.MB_ICONERROR)
		return err
	}
	windows.MessageBox(0,
		utf16Ptr(fmt.Sprintf("瞬贴自检通过。\n\n详细步骤已写入：\n%s", logPath)),
		utf16Ptr(title),
		windows.MB_OK|windows.MB_ICONINFORMATION)
	return nil
}

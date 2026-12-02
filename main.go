package main

import (
	_ "embed"
	"fmt"
	"os"
	"runtime"

	"shuntie/internal/appmsg"
)

//go:embed web/index.html
var uiHTML string

//go:embed assets/icon.ico
var iconBytes []byte

func main() {
	// HWND, WM_CLIPBOARDUPDATE, WM_HOTKEY and the WebView2/COM calls are all
	// bound to one OS thread. Lock before run() so the goroutine cannot hop
	// after CreateWindowEx / during createPanel().
	runtime.LockOSThread()
	defer func() {
		if rec := recover(); rec != nil {
			fatalError("瞬贴无法启动", appmsg.StartupFailure(fmt.Sprint(rec)))
			os.Exit(1)
		}
	}()
	if err := run(uiHTML, iconBytes); err != nil {
		fatalError("瞬贴无法启动", appmsg.StartupFailure(err.Error()))
		os.Exit(1)
	}
}

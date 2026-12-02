//go:build windows

package host

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/jchv/go-webview2/pkg/edge"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
	"shuntie/internal/applog"
	"shuntie/internal/appmsg"
	"shuntie/internal/config"
	"shuntie/internal/hotkey"
	"shuntie/internal/store"
	"shuntie/internal/winclip"
)

const (
	mutexName          = "Local\\ShunTie.SingleInstance"
	hostClass          = "ShunTieHost"
	hotkeyID           = 1
	timerClip          = 1
	timerPaste         = 2
	timerShow          = 3
	timerHide          = 4
	timerUILoad        = 5
	timerUIRetry       = 6
	timerClipPoll      = 7
	timerClipInitial   = 8
	timerPanelResize   = 9
	clipPollIntervalMS = 250
	clipInitialDelayMS = 300
	wmTrayMsg          = wmApp + 1
	wmShowPanel        = wmApp + 2
	wmInvoke           = wmApp + 3

	webview2Download = "https://go.microsoft.com/fwlink/p/?LinkId=2124703"
)

// App is the Windows tray host.
type App struct {
	cfg       *config.Store
	hist      *store.Store
	log       *applog.Logger
	uiHTML    string
	iconBytes []byte

	hInstance windows.Handle
	hostHWND  windows.HWND
	panelHWND windows.HWND
	browser   *edge.Chromium
	uiServer  *http.Server
	uiURL     string
	mutex     windows.Handle

	iconSmall  windows.Handle
	iconLarge  windows.Handle
	panelBrush windows.Handle
	hostProc   uintptr
	panelProc  uintptr

	nid       notifyIconData
	trayAdded bool

	panelVisible     bool
	closing          bool
	ignoreDeactivate bool
	ignoreClipboard  int
	clipSeq          winclip.SeqTracker
	uiReady          int32

	prevForeground windows.HWND
	pasteTarget    windows.HWND

	clipTimer  uintptr
	pasteTimer uintptr
	showTimer  uintptr
	hideTimer  uintptr

	pendingView   string
	hotkeyWarning string

	uiJobsMu sync.Mutex
	uiJobs   []*uiJob
}

var (
	appInst     *App
	lastLogPath string
)

// Run starts the tray app and blocks until exit.
func Run(uiHTML string, iconBytes []byte) (err error) {
	// Keep this goroutine on the OS thread that will create the HWND.
	// WM_CLIPBOARDUPDATE / WM_HOTKEY / WM_TIMER are delivered to that
	// thread's queue; after WebView2/COM work the goroutine could otherwise
	// migrate and GetMessage would wait on the wrong thread.
	runtime.LockOSThread()

	if selfTestRequested() {
		return RunSelfTest(true)
	}

	setDPIAware()

	var lg *applog.Logger
	if dir, dirErr := config.Dir(""); dirErr == nil {
		lastLogPath = config.LogPathIn(dir)
		lg, _ = applog.Open(lastLogPath)
	}
	if lg != nil {
		defer lg.Close()
		log.SetOutput(lg.Writer())
		log.SetFlags(log.LstdFlags)
	}

	defer func() {
		if rec := recover(); rec != nil {
			err = fmt.Errorf("%s", appmsg.StartupFailure(fmt.Sprint(rec)))
			if lg != nil {
				lg.Error("panic: %v\n%s", rec, debug.Stack())
			}
		}
		if err != nil && lg != nil {
			lg.Error("%v", err)
		}
	}()

	if lg != nil {
		lg.Info("启动瞬贴")
	}

	// Fast path: an already-running instance has a host window.
	if hwnd := findHostWindow(); hwnd != 0 {
		if lg != nil {
			lg.Info("发现已在运行的实例，正在唤出面板")
		}
		activateExisting(hwnd)
		return nil
	}

	owned, mutexHandle, mutexErr := createInstanceMutex()
	if mutexErr != nil {
		return fmt.Errorf("无法创建单实例锁：%v", mutexErr)
	}
	if !owned {
		if waitAndActivateExisting() {
			if lg != nil {
				lg.Info("单实例锁已存在，已唤出正在运行的窗口")
			}
			return nil
		}
		if lg != nil {
			lg.Error("瞬贴可能已在运行，但找不到主窗口")
		}
		windows.MessageBox(0,
			utf16Ptr("瞬贴已经在运行，但没能唤出窗口。请按 Ctrl+Shift+V 打开，或在任务栏右下角托盘（可能在「显示隐藏的图标」里）点击「瞬贴」。"),
			utf16Ptr(config.AppName),
			windows.MB_OK|windows.MB_ICONINFORMATION)
		return nil
	}

	cfg, err := config.Open("")
	if err != nil {
		windows.CloseHandle(mutexHandle)
		return fmt.Errorf("无法读取设置：%v", err)
	}
	if lastLogPath == "" {
		lastLogPath = cfg.LogPath()
	}
	hist, err := store.Open(cfg.HistoryDB())
	if err != nil {
		windows.CloseHandle(mutexHandle)
		return fmt.Errorf("无法打开本地历史数据库：%v", err)
	}
	defer hist.Close()

	if ver, verErr := webviewloader.GetInstalledVersion(); verErr != nil {
		windows.CloseHandle(mutexHandle)
		return fmt.Errorf("检查 WebView2 运行时失败：%v\n\n界面需要 Microsoft Edge WebView2。请安装后重新打开瞬贴：\n%s", verErr, webview2Download)
	} else if strings.TrimSpace(ver) == "" {
		windows.CloseHandle(mutexHandle)
		return fmt.Errorf("未检测到 Microsoft Edge WebView2 运行时，无法显示界面。\n\n请安装后再打开瞬贴：\n%s", webview2Download)
	} else if lg != nil {
		lg.Info("WebView2 版本 %s", ver)
	}

	if cfg.Get().AutoStart {
		_ = setAutoStart(true)
	}

	_ = os.MkdirAll(cfg.WebViewDir(), 0o700)

	a := &App{
		cfg:       cfg,
		hist:      hist,
		log:       lg,
		uiHTML:    uiHTML,
		iconBytes: iconBytes,
		hInstance: getModuleHandle(),
		mutex:     mutexHandle,
	}
	appInst = a
	a.hostProc = syscall.NewCallback(hostWndProc)
	a.panelProc = syscall.NewCallback(panelWndProc)
	defer a.closeMutex()

	if err := a.createHostWindow(); err != nil {
		return err
	}
	sm, _, _ := procGetSystemMetrics.Call(smCxSmIcon)
	lgIcon, _, _ := procGetSystemMetrics.Call(smCxIcon)
	a.iconSmall, a.iconLarge = loadIconsFromICO(iconBytes, int(sm), int(lgIcon))

	if err := a.addTray(); err != nil {
		return fmt.Errorf("无法创建托盘图标：%v", err)
	}
	defer a.removeTray()

	a.initClipboard()
	if err := a.registerHotkey(); err != nil {
		if lg != nil {
			lg.Error("注册快捷键失败: %v", err)
		}
		a.hotkeyWarning = fmt.Sprintf("快捷键 %s 未能注册，可能已被占用。请在设置中更换，或点击托盘图标打开。", a.cfg.Get().Hotkey)
	}
	if err := a.createPanel(); err != nil {
		return err
	}

	if launchedAsAutoStart() {
		if lg != nil {
			lg.Info("以开机自启方式启动，不自动打开面板")
		}
	} else {
		a.showPanel("")
		a.showStartupBalloon()
	}

	a.loop()
	if lg != nil {
		lg.Info("已退出")
	}
	return nil
}

func createInstanceMutex() (owned bool, handle windows.Handle, err error) {
	name := utf16Ptr(mutexName)
	h, _, e := procCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return false, 0, e
	}
	if e == windows.ERROR_ALREADY_EXISTS {
		windows.CloseHandle(windows.Handle(h))
		return false, 0, nil
	}
	return true, windows.Handle(h), nil
}

func (a *App) closeMutex() {
	if a.mutex != 0 {
		windows.CloseHandle(a.mutex)
		a.mutex = 0
	}
}

func findHostWindow() windows.HWND {
	hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(utf16Ptr(hostClass))), 0)
	return windows.HWND(hwnd)
}

func activateExisting(hwnd windows.HWND) {
	if hwnd == 0 {
		return
	}
	var pid uint32
	windows.GetWindowThreadProcessId(hwnd, &pid)
	procAllowSetForegroundWindow.Call(^uintptr(0))
	if pid != 0 {
		procAllowSetForegroundWindow.Call(uintptr(pid))
	}
	procPostMessageW.Call(uintptr(hwnd), wmShowPanel, 0, 0)
}

func waitAndActivateExisting() bool {
	for i := 0; i < 25; i++ {
		if hwnd := findHostWindow(); hwnd != 0 {
			activateExisting(hwnd)
			return true
		}
		time.Sleep(80 * time.Millisecond)
	}
	return false
}

func (a *App) createHostWindow() error {
	className := utf16Ptr(hostClass)
	wc := wndClassEx{
		Size:       uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:    a.hostProc,
		Instance:   a.hInstance,
		Cursor:     loadArrowCursor(),
		ClassName:  className,
		Background: colorWindow + 1,
		Icon:       a.iconLarge,
		IconSm:     a.iconSmall,
	}
	r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if r == 0 {
		return fmt.Errorf("注册主窗口类失败：%v", err)
	}
	// Hidden 1x1 tool window so it can receive clipboard / hotkey messages
	// and be found by FindWindow, but stays off the taskbar.
	hwnd, _, err := procCreateWindowExW.Call(
		wsExToolWindow,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16Ptr(config.AppName))),
		wsPopup,
		0, 0, 1, 1,
		0, 0, uintptr(a.hInstance), 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("创建主窗口失败：%v", err)
	}
	a.hostHWND = windows.HWND(hwnd)
	procShowWindow.Call(hwnd, swHide)
	return nil
}

func (a *App) registerHotkey() error {
	procUnregisterHotKey.Call(uintptr(a.hostHWND), hotkeyID)
	combo, err := hotkey.Parse(a.cfg.Get().Hotkey)
	if err != nil {
		combo, err = hotkey.Parse(hotkey.Default)
		if err != nil {
			return err
		}
	}
	r, _, e := procRegisterHotKey.Call(uintptr(a.hostHWND), hotkeyID, uintptr(combo.Modifiers()), uintptr(combo.VK()))
	if r == 0 {
		return fmt.Errorf("注册快捷键失败：%v", e)
	}
	return nil
}

func (a *App) loop() {
	var m msg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func hostWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	if appInst == nil {
		return defWindowProc(windows.HWND(hwnd), uint32(msg), wParam, lParam)
	}
	return appInst.handleHost(windows.HWND(hwnd), uint32(msg), wParam, lParam)
}

func panelWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	if appInst == nil {
		return defWindowProc(windows.HWND(hwnd), uint32(msg), wParam, lParam)
	}
	return appInst.handlePanel(windows.HWND(hwnd), uint32(msg), wParam, lParam)
}

func (a *App) handleHost(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmHotkey:
		if wParam == hotkeyID {
			if a.panelVisible {
				a.hidePanel(true)
			} else {
				a.showPanel("")
			}
		}
		return 0
	case wmClipboardUpdate:
		a.onClipboardUpdate()
		return 0
	case wmTimer:
		switch wParam {
		case timerClip:
			a.onClipboardDebounce()
		case timerPaste:
			a.onPasteTimer()
		case timerShow:
			a.onShowTimer()
		case timerHide:
			a.onHideTimer()
		case timerUILoad:
			a.onUILoadTimer(false)
		case timerUIRetry:
			a.onUILoadTimer(true)
		case timerClipPoll:
			a.onClipboardPoll()
		case timerClipInitial:
			a.onClipboardInitial()
		case timerPanelResize:
			a.onPanelResizeTimer()
		}
		return 0
	case wmInvoke:
		a.runUIJobs()
		return 0
	case wmTrayMsg:
		a.onTray(wParam, lParam)
		return 0
	case wmShowPanel:
		a.showPanel("")
		return 0
	case wmClose, wmDestroy:
		if !a.closing {
			a.quit()
		}
		return 0
	}
	return defWindowProc(hwnd, msg, wParam, lParam)
}

func (a *App) quit() {
	if a.closing {
		return
	}
	a.closing = true
	a.ignoreDeactivate = true
	procUnregisterHotKey.Call(uintptr(a.hostHWND), hotkeyID)
	procRemoveClipboardFormatListener.Call(uintptr(a.hostHWND))
	a.removeTray()
	a.stopUIServer()
	if a.panelHWND != 0 {
		procDestroyWindow.Call(uintptr(a.panelHWND))
		a.panelHWND = 0
	}
	if a.hostHWND != 0 {
		procDestroyWindow.Call(uintptr(a.hostHWND))
	}
	if a.iconSmall != 0 {
		procDestroyIcon.Call(uintptr(a.iconSmall))
	}
	if a.iconLarge != 0 {
		procDestroyIcon.Call(uintptr(a.iconLarge))
	}
	postQuitMessage(0)
}

func FatalError(title, msg string) {
	if lastLogPath != "" && !strings.Contains(msg, lastLogPath) {
		msg = msg + "\n\n详细记录已写入：\n" + lastLogPath
	}
	windows.MessageBox(0, utf16Ptr(msg), utf16Ptr(title), windows.MB_OK|windows.MB_ICONERROR)
}

var _ = atomic.LoadInt32

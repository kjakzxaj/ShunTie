//go:build windows

package host

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modUser32   = windows.NewLazySystemDLL("user32.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")
	modNtdll    = windows.NewLazySystemDLL("ntdll.dll")
	modShell32  = windows.NewLazySystemDLL("shell32.dll")
	modGdi32    = windows.NewLazySystemDLL("gdi32.dll")
	modDwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	modShcore   = windows.NewLazySystemDLL("shcore.dll")

	procRegisterClassExW              = modUser32.NewProc("RegisterClassExW")
	procCreateWindowExW               = modUser32.NewProc("CreateWindowExW")
	procDestroyWindow                 = modUser32.NewProc("DestroyWindow")
	procDefWindowProcW                = modUser32.NewProc("DefWindowProcW")
	procShowWindow                    = modUser32.NewProc("ShowWindow")
	procUpdateWindow                  = modUser32.NewProc("UpdateWindow")
	procGetMessageW                   = modUser32.NewProc("GetMessageW")
	procTranslateMessage              = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW              = modUser32.NewProc("DispatchMessageW")
	procPostMessageW                  = modUser32.NewProc("PostMessageW")
	procPostQuitMessage               = modUser32.NewProc("PostQuitMessage")
	procPostThreadMessageW            = modUser32.NewProc("PostThreadMessageW")
	procLoadCursorW                   = modUser32.NewProc("LoadCursorW")
	procSetForegroundWindow           = modUser32.NewProc("SetForegroundWindow")
	procGetForegroundWindow           = modUser32.NewProc("GetForegroundWindow")
	procAllowSetForegroundWindow      = modUser32.NewProc("AllowSetForegroundWindow")
	procBringWindowToTop              = modUser32.NewProc("BringWindowToTop")
	procSetWindowPos                  = modUser32.NewProc("SetWindowPos")
	procGetWindowRect                 = modUser32.NewProc("GetWindowRect")
	procGetClientRect                 = modUser32.NewProc("GetClientRect")
	procGetCursorPos                  = modUser32.NewProc("GetCursorPos")
	procSetWindowLongPtrW             = modUser32.NewProc("SetWindowLongPtrW")
	procGetWindowLongPtrW             = modUser32.NewProc("GetWindowLongPtrW")
	procGetWindowLongW                = modUser32.NewProc("GetWindowLongW")
	procSetWindowLongW                = modUser32.NewProc("SetWindowLongW")
	procSetWindowRgn                  = modUser32.NewProc("SetWindowRgn")
	procMonitorFromPoint              = modUser32.NewProc("MonitorFromPoint")
	procGetMonitorInfoW               = modUser32.NewProc("GetMonitorInfoW")
	procRegisterHotKey                = modUser32.NewProc("RegisterHotKey")
	procUnregisterHotKey              = modUser32.NewProc("UnregisterHotKey")
	procAddClipboardFormatListener    = modUser32.NewProc("AddClipboardFormatListener")
	procRemoveClipboardFormatListener = modUser32.NewProc("RemoveClipboardFormatListener")
	procOpenClipboard                 = modUser32.NewProc("OpenClipboard")
	procCloseClipboard                = modUser32.NewProc("CloseClipboard")
	procEmptyClipboard                = modUser32.NewProc("EmptyClipboard")
	procGetClipboardData              = modUser32.NewProc("GetClipboardData")
	procSetClipboardData              = modUser32.NewProc("SetClipboardData")
	procIsClipboardFormatAvailable    = modUser32.NewProc("IsClipboardFormatAvailable")
	procRegisterClipboardFormatW      = modUser32.NewProc("RegisterClipboardFormatW")
	procEnumClipboardFormats          = modUser32.NewProc("EnumClipboardFormats")
	procGetClipboardFormatNameW       = modUser32.NewProc("GetClipboardFormatNameW")
	procSendInput                     = modUser32.NewProc("SendInput")
	procAttachThreadInput             = modUser32.NewProc("AttachThreadInput")
	procIsIconic                      = modUser32.NewProc("IsIconic")
	procFindWindowW                   = modUser32.NewProc("FindWindowW")
	procSetTimer                      = modUser32.NewProc("SetTimer")
	procKillTimer                     = modUser32.NewProc("KillTimer")
	procSetFocus                      = modUser32.NewProc("SetFocus")
	procGetWindowTextW                = modUser32.NewProc("GetWindowTextW")
	procGetWindowThreadProcessId      = modUser32.NewProc("GetWindowThreadProcessId")
	procTrackPopupMenu                = modUser32.NewProc("TrackPopupMenu")
	procCreatePopupMenu               = modUser32.NewProc("CreatePopupMenu")
	procAppendMenuW                   = modUser32.NewProc("AppendMenuW")
	procDestroyMenu                   = modUser32.NewProc("DestroyMenu")
	procSetMenuDefaultItem            = modUser32.NewProc("SetMenuDefaultItem")
	procGetDpiForWindow               = modUser32.NewProc("GetDpiForWindow")
	procGetDpiForMonitor              = modShcore.NewProc("GetDpiForMonitor")
	procSetProcessDpiAwarenessContext = modUser32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDpiAwareness        = modShcore.NewProc("SetProcessDpiAwareness")
	procSetProcessDPIAware            = modUser32.NewProc("SetProcessDPIAware")
	procSystemParametersInfoW         = modUser32.NewProc("SystemParametersInfoW")
	procGetSystemMetrics              = modUser32.NewProc("GetSystemMetrics")

	procGetModuleHandleW           = modKernel32.NewProc("GetModuleHandleW")
	procGetCurrentThreadId         = modKernel32.NewProc("GetCurrentThreadId")
	procGlobalAlloc                = modKernel32.NewProc("GlobalAlloc")
	procGlobalLock                 = modKernel32.NewProc("GlobalLock")
	procGlobalUnlock               = modKernel32.NewProc("GlobalUnlock")
	procGlobalFree                 = modKernel32.NewProc("GlobalFree")
	procGlobalSize                 = modKernel32.NewProc("GlobalSize")
	procCreateMutexW               = modKernel32.NewProc("CreateMutexW")
	procOpenProcess                = modKernel32.NewProc("OpenProcess")
	procQueryFullProcessImageNameW = modKernel32.NewProc("QueryFullProcessImageNameW")
	procRtlGetVersion              = modNtdll.NewProc("RtlGetVersion")

	procShellNotifyIconW = modShell32.NewProc("Shell_NotifyIconW")

	procCreateSolidBrush   = modGdi32.NewProc("CreateSolidBrush")
	procCreateRoundRectRgn = modGdi32.NewProc("CreateRoundRectRgn")
	procDeleteObject       = modGdi32.NewProc("DeleteObject")

	procDwmSetWindowAttribute    = modDwmapi.NewProc("DwmSetWindowAttribute")
	procCreateIconFromResourceEx = modUser32.NewProc("CreateIconFromResourceEx")
	procDestroyIcon              = modUser32.NewProc("DestroyIcon")
)

const (
	wmDestroy         = 0x0002
	wmClose           = 0x0010
	wmQuit            = 0x0012
	wmSize            = 0x0005
	wmShowWindow      = 0x0018
	wmActivate        = 0x0006
	wmSetFocus        = 0x0007
	wmKillFocus       = 0x0008
	wmMove            = 0x0003
	wmMoving          = 0x0216
	wmTimer           = 0x0113
	wmHotkey          = 0x0312
	wmClipboardUpdate = 0x031D
	wmCommand         = 0x0111
	wmRButtonUp       = 0x0205
	wmLButtonUp       = 0x0202
	wmLButtonDblClk   = 0x0203
	wmContextMenu     = 0x007B
	wmDpiChanged      = 0x02E0
	wmDisplayChange   = 0x007E
	wmApp             = 0x8000
	wmNcDestroy       = 0x0082

	waInactive    = 0
	waActive      = 1
	waClickActive = 2

	wsPopup        = 0x80000000
	wsClipChildren = 0x02000000
	wsClipSiblings = 0x04000000
	wsVisible      = 0x10000000
	wsBorder       = 0x00800000
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsThickFrame   = 0x00040000

	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	wsExNoActivate = 0x08000000
	wsExAppWindow  = 0x00040000
	wsExLayered    = 0x00080000
	wsExComposited = 0x02000000

	csDblClks    = 0x0008
	csDropShadow = 0x00020000
	csHRedraw    = 0x0002
	csVRedraw    = 0x0001

	swHide           = 0
	swShow           = 5
	swShowNA         = 8
	swRestore        = 9
	swShowNoActivate = 4

	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpShowWindow   = 0x0040
	swpHideWindow   = 0x0080
	swpFrameChanged = 0x0020

	hwndTopmost   = ^uintptr(0) // -1
	hwndNotopmost = ^uintptr(1) // -2

	idiApplication = 32512
	idcArrow       = 32512
	colorWindow    = 5

	gwlExStyle  = int32(-20)
	gwlStyle    = int32(-16)
	gwlpWndProc = int32(-4)

	cfBitmap      = 2
	cfDIB         = 8
	cfUnicodeText = 13
	cfDIBV5       = 17

	gmemMoveable = 0x0002
	gmemZeroInit = 0x0040

	esPassword = 0x0020

	nifMessage         = 0x00000001
	nifIcon            = 0x00000002
	nifTip             = 0x00000004
	nifInfo            = 0x00000010
	nifShowTip         = 0x00000080
	niifInfo           = 0x00000001
	nimAdd             = 0x00000000
	nimModify          = 0x00000001
	nimDelete          = 0x00000002
	nimSetVersion      = 0x00000004
	notifyIconVersion4 = 4

	mfString       = 0x00000000
	mfSeparator    = 0x00000800
	mfChecked      = 0x00000008
	mfUnchecked    = 0x00000000
	tpmRightButton = 0x0002
	tpmReturnCmd   = 0x0100
	tpmBottomAlign = 0x0020
	tpmRightAlign  = 0x0008

	smCxSmIcon = 49
	smCySmIcon = 50
	smCxIcon   = 11
	smCyIcon   = 12
	smCxScreen = 0
	smCyScreen = 1

	monitorDefaultToNearest = 2

	dwmwaWindowCornerPreference  = 33
	dwmwcpDefault                = 0
	dwmwcpDonotround             = 1
	dwmwcpRound                  = 2
	dwmwcpRoundsmall             = 3
	dwmwaUseImmersiveDarkMode    = 20
	dwmwaUseImmersiveDarkModeOld = 19
	dwmwaBorderColor             = 34

	processQueryLimitedInformation = 0x1000

	inputKeyboard     = 1
	keyeventfKeyup    = 0x0002
	keyeventfScancode = 0x0008
	vkControl         = 0x11
	vkV               = 0x56

	maxPath = 260
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     windows.Handle
}

type point struct {
	X, Y int32
}

type rect struct {
	Left, Top, Right, Bottom int32
}

type msg struct {
	Hwnd    windows.HWND
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor rect
	RcWork    rect
	DwFlags   uint32
}

type notifyIconData struct {
	CbSize           uint32
	HWnd             windows.HWND
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            windows.Handle
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GUIDItem         windows.GUID
	HBalloonIcon     windows.Handle
}

type keyboardInput struct {
	Type uint32
	Ki   keybdInput
}

type keybdInput struct {
	Vk        uint16
	Scan      uint16
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
	_         [8]byte // padding to match MOUSEINPUT size in INPUT union
}

type osVersionInfoExW struct {
	OSVersionInfoSize uint32
	MajorVersion      uint32
	MinorVersion      uint32
	BuildNumber       uint32
	PlatformId        uint32
	CSDVersion        [128]uint16
	ServicePackMajor  uint16
	ServicePackMinor  uint16
	SuiteMask         uint16
	ProductType       byte
	Reserved          byte
}

func getModuleHandle() windows.Handle {
	h, _, _ := procGetModuleHandleW.Call(0)
	return windows.Handle(h)
}

func loadArrowCursor() windows.Handle {
	h, _, _ := procLoadCursorW.Call(0, uintptr(idcArrow))
	return windows.Handle(h)
}

func defWindowProc(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return r
}

func postQuitMessage(code int) {
	procPostQuitMessage.Call(uintptr(code))
}

func utf16Ptr(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}

func getForegroundWindow() windows.HWND {
	h, _, _ := procGetForegroundWindow.Call()
	return windows.HWND(h)
}

func isWindow(hwnd windows.HWND) bool {
	return windows.IsWindow(hwnd)
}

func windowsBuildNumber() uint32 {
	// RtlGetVersion lives in ntdll, not kernel32. Look it up explicitly so a
	// missing export cannot panic the GUI process.
	if err := procRtlGetVersion.Find(); err != nil {
		return 0
	}
	var vi osVersionInfoExW
	vi.OSVersionInfoSize = uint32(unsafe.Sizeof(vi))
	r, _, _ := procRtlGetVersion.Call(uintptr(unsafe.Pointer(&vi)))
	if r != 0 {
		return 0
	}
	return vi.BuildNumber
}

func isWindows11() bool {
	return windowsBuildNumber() >= 22000
}

func setDPIAware() {
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
	if procSetProcessDpiAwarenessContext.Find() == nil {
		r, _, _ := procSetProcessDpiAwarenessContext.Call(^uintptr(3))
		if r != 0 {
			return
		}
	}
	if procSetProcessDpiAwareness.Find() == nil {
		// PROCESS_PER_MONITOR_DPI_AWARE = 2
		r, _, _ := procSetProcessDpiAwareness.Call(2)
		if r == 0 {
			return
		}
	}
	procSetProcessDPIAware.Call()
}

func createSolidBrush(color uint32) windows.Handle {
	h, _, _ := procCreateSolidBrush.Call(uintptr(color))
	return windows.Handle(h)
}

func rgb(r, g, b uint8) uint32 {
	return uint32(r) | uint32(g)<<8 | uint32(b)<<16
}

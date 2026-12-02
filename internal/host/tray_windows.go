//go:build windows

package host

import (
	"unsafe"

	"golang.org/x/sys/windows"
	"shuntie/internal/config"
)

const (
	cmdOpen      = 1
	cmdSettings  = 2
	cmdAutoStart = 3
	cmdExit      = 4
)

func (a *App) addTray() error {
	var nid notifyIconData
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = a.hostHWND
	nid.UID = 1
	nid.UFlags = nifMessage | nifIcon | nifTip | nifShowTip
	nid.UCallbackMessage = wmApp + 1
	if a.iconSmall != 0 {
		nid.HIcon = a.iconSmall
	} else {
		nid.HIcon = a.iconLarge
	}
	copy(nid.SzTip[:], utf16Slice(config.AppName+" — 本地剪贴板历史"))
	a.nid = nid
	r, _, err := procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&a.nid)))
	if r == 0 {
		return err
	}
	a.nid.UVersion = notifyIconVersion4
	procShellNotifyIconW.Call(nimSetVersion, uintptr(unsafe.Pointer(&a.nid)))
	a.trayAdded = true
	return nil
}

func (a *App) removeTray() {
	if !a.trayAdded {
		return
	}
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&a.nid)))
	a.trayAdded = false
}

func utf16Slice(s string) []uint16 {
	u, _ := windows.UTF16FromString(s)
	return u
}

func (a *App) onTray(wParam, lParam uintptr) {
	msg := uint32(lParam & 0xFFFF)
	switch msg {
	case wmLButtonUp, wmLButtonDblClk:
		a.showPanel("")
	case wmRButtonUp, wmContextMenu:
		a.showTrayMenu()
	}
}

func (a *App) showTrayMenu() {
	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	appendMenu(menu, mfString, cmdOpen, "打开瞬贴")
	appendMenu(menu, mfString, cmdSettings, "设置")
	flags := uintptr(mfString)
	if isAutoStartEnabled() {
		flags |= mfChecked
	}
	appendMenu(menu, flags, cmdAutoStart, "开机自启")
	appendMenu(menu, mfSeparator, 0, "")
	appendMenu(menu, mfString, cmdExit, "退出")
	procSetMenuDefaultItem.Call(menu, cmdOpen, 0)
	// Required so the menu dismisses when clicking elsewhere.
	procSetForegroundWindow.Call(uintptr(a.hostHWND))
	r, _, _ := procTrackPopupMenu.Call(
		menu,
		tpmRightButton|tpmReturnCmd|tpmBottomAlign|tpmRightAlign,
		uintptr(pt.X), uintptr(pt.Y),
		0,
		uintptr(a.hostHWND),
		0,
	)
	procPostMessageW.Call(uintptr(a.hostHWND), 0x0000, 0, 0) // WM_NULL
	switch uint32(r) {
	case cmdOpen:
		a.showPanel("")
	case cmdSettings:
		a.showPanel("settings")
	case cmdAutoStart:
		a.toggleAutoStart()
	case cmdExit:
		a.quit()
	}
}

func appendMenu(menu uintptr, flags uintptr, id uint32, text string) {
	var p uintptr
	if text != "" {
		p = uintptr(unsafe.Pointer(utf16Ptr(text)))
	}
	procAppendMenuW.Call(menu, flags, uintptr(id), p)
}

func (a *App) toggleAutoStart() {
	next := !isAutoStartEnabled()
	if err := setAutoStart(next); err != nil {
		return
	}
	s := a.cfg.Get()
	s.AutoStart = next
	_ = a.cfg.Update(s)
}

func (a *App) showStartupBalloon() {
	if !a.trayAdded {
		return
	}
	body := "瞬贴已在运行。按 " + a.cfg.Get().Hotkey + " 打开历史，或点击托盘图标。图标可能在任务栏右下角的隐藏区域。"
	if a.hotkeyWarning != "" {
		body = a.hotkeyWarning
	}
	a.showTrayBalloon(config.AppName+" 已在运行", body)
}

func (a *App) showTrayBalloon(title, body string) {
	if !a.trayAdded {
		return
	}
	nid := a.nid
	nid.UFlags = nifMessage | nifIcon | nifTip | nifShowTip | nifInfo
	var infoTitle [64]uint16
	var info [256]uint16
	copy(infoTitle[:], utf16Slice(title))
	copy(info[:], utf16Slice(body))
	nid.SzInfoTitle = infoTitle
	nid.SzInfo = info
	nid.DwInfoFlags = niifInfo
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

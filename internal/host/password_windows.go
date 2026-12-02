//go:build windows

package host

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func focusedPasswordField() bool {
	var info windows.GUIThreadInfo
	info.Size = uint32(unsafe.Sizeof(info))
	fg := getForegroundWindow()
	if fg == 0 {
		return false
	}
	var pid uint32
	tid, _ := windows.GetWindowThreadProcessId(fg, &pid)
	if err := windows.GetGUIThreadInfo(tid, &info); err != nil {
		return styleIsPassword(fg)
	}
	if info.Focus != 0 && styleIsPassword(info.Focus) {
		return true
	}
	if info.CaretHandle != 0 && styleIsPassword(info.CaretHandle) {
		return true
	}
	return false
}

func styleIsPassword(hwnd windows.HWND) bool {
	if hwnd == 0 {
		return false
	}
	style, _, _ := procGetWindowLongW.Call(uintptr(hwnd), uintptr(^uint32(15))) // GWL_STYLE = -16
	if style&esPassword != 0 {
		return true
	}
	var buf [256]uint16
	n, err := windows.GetClassName(hwnd, &buf[0], 256)
	if err != nil || n == 0 {
		return false
	}
	class := windows.UTF16ToString(buf[:n])
	// Common password-box classes in native apps.
	switch class {
	case "PasswordBox", "PasswordBoxEdit":
		return true
	}
	return false
}

func foregroundProcessPath(hwnd windows.HWND) string {
	if hwnd == 0 {
		return ""
	}
	var pid uint32
	windows.GetWindowThreadProcessId(hwnd, &pid)
	if pid == 0 {
		return ""
	}
	h, _, err := procOpenProcess.Call(processQueryLimitedInformation, 0, uintptr(pid))
	if h == 0 {
		_ = err
		return ""
	}
	defer windows.CloseHandle(windows.Handle(h))
	var buf [maxPath]uint16
	size := uint32(len(buf))
	r, _, _ := procQueryFullProcessImageNameW.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:size])
}

func windowTitle(hwnd windows.HWND) string {
	if hwnd == 0 {
		return ""
	}
	var buf [512]uint16
	n, _, _ := procGetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), 512)
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

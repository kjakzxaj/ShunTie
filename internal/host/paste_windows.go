//go:build windows

package host

import (
	"bytes"
	"image"
	"time"
	"unsafe"

	"shuntie/internal/cliputil"
	"shuntie/internal/store"

	"golang.org/x/sys/windows"
)

func (a *App) copyItem(id int64) error {
	it, err := a.hist.Get(id)
	if err != nil {
		return err
	}
	return a.writeHistoryToClipboard(it)
}

func (a *App) writeHistoryToClipboard(it store.Item) error {
	needWrite := true
	if it.Kind == cliputil.KindText {
		// If it is already on the clipboard, skip the write to stay snappier.
		if cur, _, _, ok := a.peekText(); ok && cur == it.Text {
			needWrite = false
		}
	}
	if !needWrite {
		return nil
	}
	a.ignoreClipboard++
	if it.Kind == cliputil.KindImage {
		var img image.Image
		if len(it.Image) > 0 {
			img, _ = cliputil.DecodeImage(it.Image)
		}
		if err := a.writeClipboardImage(it.Image, img); err != nil {
			if a.ignoreClipboard > 0 {
				a.ignoreClipboard--
			}
			return err
		}
	} else {
		if err := a.writeClipboardText(it.Text); err != nil {
			if a.ignoreClipboard > 0 {
				a.ignoreClipboard--
			}
			return err
		}
	}
	return nil
}

func (a *App) pasteItem(id int64) error {
	it, err := a.hist.Get(id)
	if err != nil {
		return err
	}
	target := a.prevForeground
	a.hidePanel(false)

	if err := a.writeHistoryToClipboard(it); err != nil {
		return err
	}

	a.pasteTarget = target
	if a.pasteTimer != 0 {
		procKillTimer.Call(uintptr(a.hostHWND), a.pasteTimer)
	}
	h, _, _ := procSetTimer.Call(uintptr(a.hostHWND), 2, 30, 0)
	a.pasteTimer = h
	return nil
}

func (a *App) peekText() (string, map[string][]byte, image.Image, bool) {
	formats, text, img, ok := a.readClipboard()
	return text, formats, img, ok
}

func (a *App) onPasteTimer() {
	if a.pasteTimer != 0 {
		procKillTimer.Call(uintptr(a.hostHWND), a.pasteTimer)
		a.pasteTimer = 0
	}
	target := a.pasteTarget
	a.pasteTarget = 0
	if target != 0 && isWindow(target) {
		restoreForeground(target)
		time.Sleep(15 * time.Millisecond)
	}
	sendCtrlV()
}

func restoreForeground(hwnd windows.HWND) {
	if hwnd == 0 || !isWindow(hwnd) {
		return
	}
	fg := getForegroundWindow()
	var fgPID, tgtPID uint32
	fgTID, _ := windows.GetWindowThreadProcessId(fg, &fgPID)
	tgtTID, _ := windows.GetWindowThreadProcessId(hwnd, &tgtPID)
	cur, _, _ := procGetCurrentThreadId.Call()
	if fgTID != 0 {
		procAttachThreadInput.Call(cur, uintptr(fgTID), 1)
	}
	if tgtTID != 0 && tgtTID != fgTID {
		procAttachThreadInput.Call(cur, uintptr(tgtTID), 1)
	}
	iconic, _, _ := procIsIconic.Call(uintptr(hwnd))
	if iconic != 0 {
		procShowWindow.Call(uintptr(hwnd), swRestore)
	}
	procAllowSetForegroundWindow.Call(^uintptr(0)) // ASFW_ANY
	procBringWindowToTop.Call(uintptr(hwnd))
	procSetForegroundWindow.Call(uintptr(hwnd))
	if fgTID != 0 {
		procAttachThreadInput.Call(cur, uintptr(fgTID), 0)
	}
	if tgtTID != 0 && tgtTID != fgTID {
		procAttachThreadInput.Call(cur, uintptr(tgtTID), 0)
	}
}

func sendCtrlV() {
	inputs := []keyboardInput{
		{Type: inputKeyboard, Ki: keybdInput{Vk: vkControl}},
		{Type: inputKeyboard, Ki: keybdInput{Vk: vkV}},
		{Type: inputKeyboard, Ki: keybdInput{Vk: vkV, Flags: keyeventfKeyup}},
		{Type: inputKeyboard, Ki: keybdInput{Vk: vkControl, Flags: keyeventfKeyup}},
	}
	procSendInput.Call(uintptr(len(inputs)), uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(inputs[0]))
}

// silence unused import if any
var _ = bytes.Equal

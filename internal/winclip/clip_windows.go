//go:build windows

package winclip

import (
	"bytes"
	"fmt"
	"image"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"shuntie/internal/cliputil"
)

const (
	CFText        = 1
	CFBitmap      = 2
	CFDIB         = 8
	CFUnicodeText = 13
	CFDIBV5       = 17

	gmemMoveable = 0x0002
	cpACP        = 0
)

var (
	modUser32   = windows.NewLazySystemDLL("user32.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procOpenClipboard                 = modUser32.NewProc("OpenClipboard")
	procCloseClipboard                = modUser32.NewProc("CloseClipboard")
	procEmptyClipboard                = modUser32.NewProc("EmptyClipboard")
	procGetClipboardData              = modUser32.NewProc("GetClipboardData")
	procSetClipboardData              = modUser32.NewProc("SetClipboardData")
	procIsClipboardFormatAvailable    = modUser32.NewProc("IsClipboardFormatAvailable")
	procEnumClipboardFormats          = modUser32.NewProc("EnumClipboardFormats")
	procGetClipboardFormatNameW       = modUser32.NewProc("GetClipboardFormatNameW")
	procAddClipboardFormatListener    = modUser32.NewProc("AddClipboardFormatListener")
	procRemoveClipboardFormatListener = modUser32.NewProc("RemoveClipboardFormatListener")
	procGetClipboardSequenceNumber    = modUser32.NewProc("GetClipboardSequenceNumber")
	procRegisterClipboardFormatW      = modUser32.NewProc("RegisterClipboardFormatW")

	procGlobalAlloc         = modKernel32.NewProc("GlobalAlloc")
	procGlobalLock          = modKernel32.NewProc("GlobalLock")
	procGlobalUnlock        = modKernel32.NewProc("GlobalUnlock")
	procGlobalSize          = modKernel32.NewProc("GlobalSize")
	procGlobalFree          = modKernel32.NewProc("GlobalFree")
	procMultiByteToWideChar = modKernel32.NewProc("MultiByteToWideChar")
)

// Contents is what we could read from the clipboard in a single OpenClipboard session.
type Contents struct {
	Formats    map[string][]byte
	Text       string
	TextSource string // "CF_UNICODETEXT" or "CF_TEXT"
	Image      image.Image
	HasUnicode bool
	HasANSI    bool
	HasImage   bool
}

// SequenceNumber returns the current clipboard sequence number, or 0 if the API is missing.
func SequenceNumber() uint32 {
	if err := procGetClipboardSequenceNumber.Find(); err != nil {
		return 0
	}
	r, _, _ := procGetClipboardSequenceNumber.Call()
	return uint32(r)
}

// SequenceNumberAvailable reports whether GetClipboardSequenceNumber could be bound.
func SequenceNumberAvailable() bool {
	return procGetClipboardSequenceNumber.Find() == nil
}

// AddListener registers hwnd for WM_CLIPBOARDUPDATE.
func AddListener(hwnd windows.HWND) error {
	r, _, e := procAddClipboardFormatListener.Call(uintptr(hwnd))
	if r == 0 {
		if e != nil && e != windows.ERROR_SUCCESS {
			return fmt.Errorf("AddClipboardFormatListener: %v", e)
		}
		return fmt.Errorf("AddClipboardFormatListener 失败")
	}
	return nil
}

// RemoveListener unregisters a clipboard listener.
func RemoveListener(hwnd windows.HWND) {
	procRemoveClipboardFormatListener.Call(uintptr(hwnd))
}

// Open opens the clipboard, retrying briefly if another owner holds it.
func Open(hwnd windows.HWND) error {
	var err error
	for i := 0; i < 8; i++ {
		r, _, e := procOpenClipboard.Call(uintptr(hwnd))
		if r != 0 {
			return nil
		}
		err = e
		time.Sleep(15 * time.Millisecond)
	}
	if err == nil || err == windows.ERROR_SUCCESS {
		return fmt.Errorf("OpenClipboard 失败")
	}
	return fmt.Errorf("OpenClipboard: %v", err)
}

// Close closes the clipboard.
func Close() {
	procCloseClipboard.Call()
}

// FormatAvailable reports whether a standard or registered format is on the clipboard.
func FormatAvailable(format uint32) bool {
	r, _, _ := procIsClipboardFormatAvailable.Call(uintptr(format))
	return r != 0
}

// Read opens the clipboard, reads unicode text (falling back to CF_TEXT), and any image.
func Read(hwnd windows.HWND) (Contents, error) {
	var c Contents
	if err := Open(hwnd); err != nil {
		return c, err
	}
	defer Close()
	return readOpened(), nil
}

func readOpened() Contents {
	var c Contents
	c.Formats = enumClipboardFormats()
	c.HasUnicode = FormatAvailable(CFUnicodeText)
	c.HasANSI = FormatAvailable(CFText)
	if t := readUnicodeText(); t != "" {
		c.Text = t
		c.TextSource = "CF_UNICODETEXT"
	} else if t := readANSIText(); t != "" {
		c.Text = t
		c.TextSource = "CF_TEXT"
	}
	if img := readImage(); img != nil {
		c.Image = img
		c.HasImage = true
	}
	return c
}

func readUnicodeText() string {
	if !FormatAvailable(CFUnicodeText) {
		return ""
	}
	data := clipboardFormatBytes(CFUnicodeText)
	if len(data) < 2 {
		return ""
	}
	n := len(data) / 2
	u := unsafe.Slice((*uint16)(unsafe.Pointer(&data[0])), n)
	for len(u) > 0 && u[len(u)-1] == 0 {
		u = u[:len(u)-1]
	}
	if len(u) == 0 {
		return ""
	}
	return windows.UTF16ToString(u)
}

func readANSIText() string {
	if !FormatAvailable(CFText) {
		return ""
	}
	data := clipboardFormatBytes(CFText)
	if i := bytes.IndexByte(data, 0); i >= 0 {
		data = data[:i]
	}
	if len(data) == 0 {
		return ""
	}
	return acpToString(data)
}

func acpToString(b []byte) string {
	n, _, _ := procMultiByteToWideChar.Call(cpACP, 0, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0, 0)
	if n == 0 {
		// Last-resort: treat as Latin-1 so we don't silently drop the copy.
		return string(b)
	}
	buf := make([]uint16, n)
	procMultiByteToWideChar.Call(cpACP, 0, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(&buf[0])), n)
	return windows.UTF16ToString(buf)
}

func readImage() image.Image {
	if pngFmt := registeredFormat("PNG"); pngFmt != 0 {
		if FormatAvailable(pngFmt) {
			if img := decodePNG(pngFmt); img != nil {
				return img
			}
		}
	}
	for _, id := range []uint32{CFDIB, CFDIBV5} {
		if !FormatAvailable(id) {
			continue
		}
		data := clipboardFormatBytes(id)
		if len(data) <= 40 {
			continue
		}
		img, err := cliputil.DecodeDIB(data)
		if err == nil {
			return img
		}
	}
	return nil
}

func decodePNG(id uint32) image.Image {
	data := clipboardFormatBytes(id)
	if len(data) == 0 {
		return nil
	}
	img, err := cliputil.DecodeImage(data)
	if err != nil {
		return nil
	}
	return img
}

func enumClipboardFormats() map[string][]byte {
	out := map[string][]byte{}
	var fmtID uintptr
	for {
		fmtID, _, _ = procEnumClipboardFormats.Call(fmtID)
		if fmtID == 0 {
			break
		}
		name := clipboardFormatName(uint32(fmtID))
		if name == "" {
			continue
		}
		switch name {
		case "ExcludeClipboardContentFromMonitorProcessing", "CanIncludeInClipboardHistory":
			if data := clipboardFormatBytes(uint32(fmtID)); len(data) > 0 {
				out[name] = data
			} else {
				out[name] = []byte{1}
			}
		default:
			out[name] = nil
		}
	}
	return out
}

func clipboardFormatName(id uint32) string {
	buf := make([]uint16, 128)
	n, _, _ := procGetClipboardFormatNameW.Call(uintptr(id), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func clipboardFormatBytes(id uint32) []byte {
	h, _, _ := procGetClipboardData.Call(uintptr(id))
	if h == 0 {
		return nil
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return nil
	}
	defer procGlobalUnlock.Call(h)
	size, _, _ := procGlobalSize.Call(h)
	if size == 0 {
		return nil
	}
	return bytes.Clone(unsafe.Slice((*byte)(unsafe.Pointer(ptr)), int(size)))
}

func registeredFormat(name string) uint32 {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0
	}
	r, _, _ := procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(p)))
	return uint32(r)
}

// WriteUnicodeText replaces the clipboard with a single Unicode text payload.
func WriteUnicodeText(hwnd windows.HWND, text string) error {
	u, err := windows.UTF16FromString(text)
	if err != nil {
		return err
	}
	if err := Open(hwnd); err != nil {
		return err
	}
	defer Close()
	procEmptyClipboard.Call()
	h, err := allocCopy(unsafe.Slice((*byte)(unsafe.Pointer(&u[0])), len(u)*2))
	if err != nil {
		return err
	}
	if r, _, e := procSetClipboardData.Call(CFUnicodeText, h); r == 0 {
		procGlobalFree.Call(h)
		if e != nil && e != windows.ERROR_SUCCESS {
			return fmt.Errorf("SetClipboardData: %v", e)
		}
		return fmt.Errorf("SetClipboardData 失败")
	}
	return nil
}

// WriteImage places PNG and/or DIB data on the clipboard.
func WriteImage(hwnd windows.HWND, png []byte, img image.Image) error {
	if err := Open(hwnd); err != nil {
		return err
	}
	defer Close()
	procEmptyClipboard.Call()
	if len(png) > 0 {
		if h, err := allocCopy(png); err == nil {
			pngFmt := registeredFormat("PNG")
			if r, _, _ := procSetClipboardData.Call(uintptr(pngFmt), h); r == 0 {
				procGlobalFree.Call(h)
			}
		}
	}
	if img != nil {
		if dib, err := cliputil.EncodeDIB(img); err == nil {
			if h, err := allocCopy(dib); err == nil {
				if r, _, _ := procSetClipboardData.Call(CFDIB, h); r == 0 {
					procGlobalFree.Call(h)
				}
			}
		}
	}
	return nil
}

// Snapshot is a best-effort copy of text and image bytes used to restore the clipboard.
type Snapshot struct {
	Unicode *string
	ANSI    []byte
	PNG     []byte
	DIB     []byte
}

// SaveSnapshot copies the current clipboard formats we know how to restore.
func SaveSnapshot(hwnd windows.HWND) (Snapshot, error) {
	var s Snapshot
	if err := Open(hwnd); err != nil {
		return s, err
	}
	defer Close()
	if FormatAvailable(CFUnicodeText) {
		t := readUnicodeText()
		s.Unicode = &t
	}
	if FormatAvailable(CFText) {
		s.ANSI = clipboardFormatBytes(CFText)
	}
	if pngFmt := registeredFormat("PNG"); pngFmt != 0 && FormatAvailable(pngFmt) {
		s.PNG = clipboardFormatBytes(pngFmt)
	}
	if FormatAvailable(CFDIB) {
		s.DIB = clipboardFormatBytes(CFDIB)
	}
	return s, nil
}

// Restore writes a previously saved snapshot back to the clipboard.
func Restore(hwnd windows.HWND, s Snapshot) error {
	if err := Open(hwnd); err != nil {
		return err
	}
	defer Close()
	procEmptyClipboard.Call()
	if s.Unicode != nil {
		u, err := windows.UTF16FromString(*s.Unicode)
		if err == nil {
			if h, err := allocCopy(unsafe.Slice((*byte)(unsafe.Pointer(&u[0])), len(u)*2)); err == nil {
				if r, _, _ := procSetClipboardData.Call(CFUnicodeText, h); r == 0 {
					procGlobalFree.Call(h)
				}
			}
		}
	}
	if len(s.ANSI) > 0 {
		if h, err := allocCopy(s.ANSI); err == nil {
			if r, _, _ := procSetClipboardData.Call(CFText, h); r == 0 {
				procGlobalFree.Call(h)
			}
		}
	}
	if len(s.PNG) > 0 {
		if h, err := allocCopy(s.PNG); err == nil {
			pngFmt := registeredFormat("PNG")
			if r, _, _ := procSetClipboardData.Call(uintptr(pngFmt), h); r == 0 {
				procGlobalFree.Call(h)
			}
		}
	}
	if len(s.DIB) > 0 {
		if h, err := allocCopy(s.DIB); err == nil {
			if r, _, _ := procSetClipboardData.Call(CFDIB, h); r == 0 {
				procGlobalFree.Call(h)
			}
		}
	}
	return nil
}

func allocCopy(data []byte) (uintptr, error) {
	if len(data) == 0 {
		return 0, fmt.Errorf("空数据")
	}
	h, _, err := procGlobalAlloc.Call(gmemMoveable, uintptr(len(data)))
	if h == 0 {
		return 0, err
	}
	ptr, _, err := procGlobalLock.Call(h)
	if ptr == 0 {
		procGlobalFree.Call(h)
		return 0, err
	}
	dst := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), len(data))
	copy(dst, data)
	procGlobalUnlock.Call(h)
	return h, nil
}

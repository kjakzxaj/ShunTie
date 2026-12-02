//go:build windows

package host

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2/pkg/edge"
)

// controllerIsVisible calls ICoreWebView2Controller.GetIsVisible. The
// go-webview2 binding exposes PutIsVisible but not the getter, so we
// invoke the COM vtable slot directly. The layout must stay in sync with
// ICoreWebView2Controller: IUnknown then GetIsVisible.
func controllerIsVisible(ctl *edge.ICoreWebView2Controller) (bool, error) {
	if ctl == nil {
		return false, fmt.Errorf("无控制器")
	}
	type vtbl struct {
		queryInterface, addRef, release uintptr
		getIsVisible                    uintptr
	}
	type obj struct{ vtbl *vtbl }
	o := (*obj)(unsafe.Pointer(ctl))
	if o.vtbl == nil || o.vtbl.getIsVisible == 0 {
		return false, fmt.Errorf("无法调用 GetIsVisible")
	}
	var vis int32
	hr, _, callErr := syscall.SyscallN(o.vtbl.getIsVisible, uintptr(unsafe.Pointer(ctl)), uintptr(unsafe.Pointer(&vis)))
	if hr != 0 {
		if callErr != 0 {
			return false, fmt.Errorf("GetIsVisible: %v", callErr)
		}
		return false, fmt.Errorf("GetIsVisible HRESULT 0x%x", hr)
	}
	return vis != 0, nil
}

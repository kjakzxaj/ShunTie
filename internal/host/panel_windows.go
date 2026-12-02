//go:build windows

package host

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync/atomic"
	"unsafe"

	"github.com/jchv/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
	"shuntie/internal/config"
	"shuntie/internal/hotkey"
	"shuntie/internal/uiapi"
)

const (
	panelWidth  = 420
	panelHeight = 580
)

func (a *App) createPanel() error {
	className := utf16Ptr("ShunTiePanel")
	cursor := loadArrowCursor()
	bg := createSolidBrush(rgb(27, 29, 36))
	a.panelBrush = bg
	wc := wndClassEx{
		Size:       uint32(unsafe.Sizeof(wndClassEx{})),
		Style:      csDropShadow | csDblClks,
		WndProc:    a.panelProc,
		Instance:   a.hInstance,
		Cursor:     cursor,
		Background: bg,
		ClassName:  className,
		Icon:       a.iconLarge,
		IconSm:     a.iconSmall,
	}
	r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if r == 0 {
		return fmt.Errorf("注册面板窗口类失败: %v", err)
	}

	style := uintptr(wsPopup | wsClipChildren | wsClipSiblings)
	ex := uintptr(wsExToolWindow | wsExTopmost)
	hwnd, _, err := procCreateWindowExW.Call(
		ex,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16Ptr(config.AppName))),
		style,
		0, 0, 100, 100,
		0, 0, uintptr(a.hInstance), 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("创建面板窗口失败: %v", err)
	}
	a.panelHWND = windows.HWND(hwnd)
	a.applyPanelChrome()

	chromium := edge.NewChromium()
	chromium.DataPath = a.cfg.WebViewDir()
	chromium.MessageCallback = a.onWebMessage
	chromium.NavigationCompletedCallback = func(sender *edge.ICoreWebView2, args *edge.ICoreWebView2NavigationCompletedEventArgs) {
		atomic.StoreInt32(&a.uiReady, 1)
		if a.log != nil {
			a.log.Info("界面加载完成")
		}
		if a.panelVisible {
			a.showWebView()
			a.pushShowToUI()
			a.pushListToUI()
		} else {
			a.resizePanelBrowser()
		}
	}
	if !chromium.Embed(uintptr(a.panelHWND)) {
		return fmt.Errorf("未能初始化 WebView2，无法显示界面。\n\n请安装 Microsoft Edge WebView2 运行时后重新打开瞬贴：\n%s", webview2Download)
	}
	if settings, err := chromium.GetSettings(); err == nil {
		_ = settings.PutAreDefaultContextMenusEnabled(false)
		_ = settings.PutAreDevToolsEnabled(false)
		_ = settings.PutIsStatusBarEnabled(false)
		_ = settings.PutIsZoomControlEnabled(false)
	}
	if ctl := chromium.GetController(); ctl != nil {
		if c2 := ctl.GetICoreWebView2Controller2(); c2 != nil {
			_ = c2.PutDefaultBackgroundColor(edge.COREWEBVIEW2_COLOR{A: 255, R: 27, G: 29, B: 36})
		}
	}
	chromium.Init(`window.external={invoke:s=>window.chrome.webview.postMessage(s)}`)
	a.browser = chromium
	a.resizePanelBrowser()
	a.navigateUI()
	procShowWindow.Call(uintptr(a.panelHWND), swHide)
	return nil
}

func (a *App) navigateUI() {
	atomic.StoreInt32(&a.uiReady, 0)
	url, err := a.startUIServer()
	if err != nil {
		if a.log != nil {
			a.log.Error("无法启动本界面服务，改用内嵌页面: %v", err)
		}
		a.browser.NavigateToString(a.uiHTML)
	} else {
		a.uiURL = url
		if a.log != nil {
			a.log.Info("界面地址 %s", url)
		}
		a.browser.Navigate(url)
	}
	a.armUILoadTimer(false)
}

func (a *App) armUILoadTimer(retry bool) {
	if a.hostHWND == 0 {
		return
	}
	id := uintptr(timerUILoad)
	if retry {
		id = timerUIRetry
	}
	procKillTimer.Call(uintptr(a.hostHWND), id)
	procSetTimer.Call(uintptr(a.hostHWND), id, 4000, 0)
}

func (a *App) onUILoadTimer(retry bool) {
	id := uintptr(timerUILoad)
	if retry {
		id = timerUIRetry
	}
	procKillTimer.Call(uintptr(a.hostHWND), id)
	if atomic.LoadInt32(&a.uiReady) == 1 || a.closing || a.browser == nil {
		return
	}
	if !retry {
		if a.log != nil {
			a.log.Error("界面未在时限内完成加载，尝试内嵌页面")
		}
		a.browser.NavigateToString(a.uiHTML)
		a.armUILoadTimer(true)
		return
	}
	if a.log != nil {
		a.log.Error("界面两次加载均未完成")
	}
	msg := "界面未能显示。请确认已安装 Microsoft Edge WebView2 运行时后重新打开瞬贴。\n\n" + webview2Download
	if lastLogPath != "" {
		msg += "\n\n详细记录见：\n" + lastLogPath
	}
	windows.MessageBox(0, utf16Ptr(msg), utf16Ptr(config.AppName+"无法显示界面"), windows.MB_OK|windows.MB_ICONERROR)
}

func (a *App) pushShowToUI() {
	if a.browser == nil {
		return
	}
	view := a.pendingView
	if view == "" {
		view = "list"
	}
	a.evalJS(fmt.Sprintf(`window.__shuntieShow && window.__shuntieShow(%s,%s)`, jsString(view), jsString(a.cfg.Get().Hotkey)))
}

func (a *App) pushListToUI() {
	if a.browser == nil {
		return
	}
	res, err := a.listItemsResult("")
	if err != nil {
		a.evalJS(`window.__shuntieLoadError && window.__shuntieLoadError("无法读取历史")`)
		return
	}
	b, err := json.Marshal(res)
	if err != nil {
		if a.log != nil {
			a.log.Error("序列化历史列表失败: %v", err)
		}
		a.evalJS(`window.__shuntieLoadError && window.__shuntieLoadError("无法读取历史")`)
		return
	}
	a.evalJS(fmt.Sprintf(`window.__shuntiePreview && window.__shuntiePreview(%s)`, string(b)))
	if a.log != nil {
		a.log.Info("已向界面推送历史 %d 条", len(res.Items))
	}
}

func (a *App) resizePanelBrowser() {
	a.resizePanelBrowserEx(false)
}

func (a *App) resizePanelBrowserEx(logOK bool) {
	if a.browser == nil || a.panelHWND == 0 {
		return
	}
	var rc rect
	procGetClientRect.Call(uintptr(a.panelHWND), uintptr(unsafe.Pointer(&rc)))
	cw, ch := rc.Right-rc.Left, rc.Bottom-rc.Top
	a.browser.Resize()
	_ = a.browser.NotifyParentWindowPositionChanged()
	if !a.inspectWebView(cw, ch, logOK) {
		if err := a.browser.Show(); err != nil && a.log != nil {
			a.log.Error("WebView2 Show 失败: %v", err)
		}
		a.browser.Resize()
		_ = a.browser.NotifyParentWindowPositionChanged()
		_ = a.inspectWebView(cw, ch, true)
	}
}

// inspectWebView logs client size, controller bounds and IsVisible (never page content).
// It returns true when the controller is visible and has a non-zero area.
func (a *App) inspectWebView(clientW, clientH int32, logOK bool) bool {
	ctl := a.browser.GetController()
	var bw, bh int32
	var left, top, right, bottom int32
	vis := false
	visKnown := false
	if ctl != nil {
		if b, err := ctl.GetBounds(); err != nil {
			if a.log != nil {
				a.log.Error("读取 WebView2 bounds 失败: %v", err)
			}
		} else if b != nil {
			left, top, right, bottom = b.Left, b.Top, b.Right, b.Bottom
			bw, bh = b.Right-b.Left, b.Bottom-b.Top
		}
		if v, err := controllerIsVisible(ctl); err != nil {
			if a.log != nil {
				a.log.Error("读取 WebView2 IsVisible 失败: %v", err)
			}
		} else {
			vis, visKnown = v, true
		}
	}
	area := int64(bw) * int64(bh)
	ok := visKnown && vis && area > 0 && clientW > 0 && clientH > 0
	if a.log != nil {
		visText := "未知"
		if visKnown {
			if vis {
				visText = "true"
			} else {
				visText = "false"
			}
		}
		msg := fmt.Sprintf("WebView2 客户区 %d×%d，controller bounds=(%d,%d)-(%d,%d) 面积 %d，IsVisible=%s",
			clientW, clientH, left, top, right, bottom, area, visText)
		if !ok {
			if a.panelVisible || logOK {
				a.log.Error("%s，正在重新 Show 并 Resize", msg)
			}
		} else if logOK {
			a.log.Info("%s", msg)
		}
	}
	return ok
}

func (a *App) showWebView() {
	if a.browser == nil {
		return
	}
	if err := a.browser.Show(); err != nil && a.log != nil {
		a.log.Error("WebView2 Show 失败: %v", err)
	}
	a.resizePanelBrowserEx(true)
	if err := a.browser.Show(); err != nil && a.log != nil {
		a.log.Error("WebView2 再次 Show 失败: %v", err)
	}
}

func (a *App) applyPanelChrome() {
	hwnd := a.panelHWND
	if hwnd == 0 {
		return
	}
	if procDwmSetWindowAttribute.Find() == nil {
		dark := uint32(1)
		procDwmSetWindowAttribute.Call(uintptr(hwnd), dwmwaUseImmersiveDarkMode, uintptr(unsafe.Pointer(&dark)), 4)
		procDwmSetWindowAttribute.Call(uintptr(hwnd), dwmwaUseImmersiveDarkModeOld, uintptr(unsafe.Pointer(&dark)), 4)
		if isWindows11() {
			pref := uint32(dwmwcpRound)
			procDwmSetWindowAttribute.Call(uintptr(hwnd), dwmwaWindowCornerPreference, uintptr(unsafe.Pointer(&pref)), 4)
			border := uint32(0x003A3D4A) // BGR
			procDwmSetWindowAttribute.Call(uintptr(hwnd), dwmwaBorderColor, uintptr(unsafe.Pointer(&border)), 4)
		}
	}
	if !isWindows11() {
		a.applyRoundRegion()
	}
}

func (a *App) applyRoundRegion() {
	var rc rect
	procGetWindowRect.Call(uintptr(a.panelHWND), uintptr(unsafe.Pointer(&rc)))
	w := rc.Right - rc.Left
	h := rc.Bottom - rc.Top
	if w <= 0 || h <= 0 {
		return
	}
	rad := int32(float64(a.dpi()) * 18 / 96)
	rgn, _, _ := procCreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), uintptr(rad), uintptr(rad))
	if rgn != 0 {
		procSetWindowRgn.Call(uintptr(a.panelHWND), rgn, 1)
	}
}

func (a *App) dpi() int {
	if a.panelHWND != 0 && procGetDpiForWindow.Find() == nil {
		d, _, _ := procGetDpiForWindow.Call(uintptr(a.panelHWND))
		if d != 0 {
			return int(d)
		}
	}
	return 96
}

func (a *App) handlePanel(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmActivate:
		if wParam == waInactive && a.panelVisible && !a.ignoreDeactivate && !a.closing {
			a.hidePanel(true)
		}
		return 0
	case wmShowWindow:
		// Resize first, then DefWindowProc so Windows can show/hide the
		// WebView2 child HWND. Returning 0 here leaves the child hidden
		// while the parent (dark rounded frame) is already visible.
		a.resizePanelBrowser()
		return defWindowProc(hwnd, msg, wParam, lParam)
	case wmSize:
		a.resizePanelBrowser()
		if !isWindows11() {
			a.applyRoundRegion()
		}
		return defWindowProc(hwnd, msg, wParam, lParam)
	case wmMove, wmMoving:
		if a.browser != nil {
			_ = a.browser.NotifyParentWindowPositionChanged()
		}
		return defWindowProc(hwnd, msg, wParam, lParam)
	case wmDpiChanged:
		a.positionPanel()
		return 0
	case wmClose:
		a.hidePanel(false)
		return 0
	case wmDestroy:
		return 0
	}
	return defWindowProc(hwnd, msg, wParam, lParam)
}

func (a *App) showPanel(view string) {
	if a.closing {
		return
	}
	fg := getForegroundWindow()
	if fg != 0 && fg != a.panelHWND && fg != a.hostHWND {
		a.prevForeground = fg
	}
	a.ignoreDeactivate = true
	a.positionPanel()
	procShowWindow.Call(uintptr(a.panelHWND), swShow)
	restoreForeground(a.panelHWND)
	if view == "" {
		view = "list"
	}
	a.pendingView = view
	a.panelVisible = true
	// After the first SW_SHOW, explicitly Show the WebView2 controller and
	// Resize again. Do not rely on the parent ShowWindow alone.
	a.showWebView()
	if a.browser != nil {
		a.browser.Focus()
		if atomic.LoadInt32(&a.uiReady) == 1 {
			a.pushShowToUI()
			a.pushListToUI()
		}
	}
	if a.hostHWND != 0 {
		procKillTimer.Call(uintptr(a.hostHWND), timerPanelResize)
		procSetTimer.Call(uintptr(a.hostHWND), timerPanelResize, 50, 0)
	}
	// Allow deactivate-to-close after the window is up and focused.
	if a.showTimer != 0 {
		procKillTimer.Call(uintptr(a.hostHWND), a.showTimer)
	}
	h, _, _ := procSetTimer.Call(uintptr(a.hostHWND), 3, 180, 0)
	a.showTimer = h
}

func (a *App) onShowTimer() {
	if a.showTimer != 0 {
		procKillTimer.Call(uintptr(a.hostHWND), a.showTimer)
		a.showTimer = 0
	}
	a.ignoreDeactivate = false
	a.showWebView()
	if a.browser != nil {
		a.browser.Focus()
	}
}

func (a *App) onPanelResizeTimer() {
	procKillTimer.Call(uintptr(a.hostHWND), timerPanelResize)
	a.showWebView()
}

func (a *App) hidePanel(animate bool) {
	if !a.panelVisible && !isWindowVisible(a.panelHWND) {
		return
	}
	a.panelVisible = false
	a.ignoreDeactivate = true
	if animate && a.browser != nil {
		a.evalJS(`window.__shuntieHide && window.__shuntieHide()`)
		// Hide native window almost immediately so click-through feels instant.
		if a.hideTimer != 0 {
			procKillTimer.Call(uintptr(a.hostHWND), a.hideTimer)
		}
		h, _, _ := procSetTimer.Call(uintptr(a.hostHWND), 4, 140, 0)
		a.hideTimer = h
		return
	}
	a.hideWebView()
	procShowWindow.Call(uintptr(a.panelHWND), swHide)
}

func (a *App) onHideTimer() {
	if a.hideTimer != 0 {
		procKillTimer.Call(uintptr(a.hostHWND), a.hideTimer)
		a.hideTimer = 0
	}
	a.hideWebView()
	procShowWindow.Call(uintptr(a.panelHWND), swHide)
}

func (a *App) hideWebView() {
	if a.browser == nil {
		return
	}
	if err := a.browser.Hide(); err != nil && a.log != nil {
		a.log.Error("WebView2 Hide 失败: %v", err)
	}
}

func isWindowVisible(hwnd windows.HWND) bool {
	return windows.IsWindowVisible(hwnd)
}

func (a *App) positionPanel() {
	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	mi := monitorInfo{CbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
	mon, _, _ := procMonitorFromPoint.Call(uintptr(uint32(pt.X))|uintptr(uint32(pt.Y))<<32, monitorDefaultToNearest)
	if mon != 0 {
		procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	} else {
		cx, _, _ := procGetSystemMetrics.Call(smCxScreen)
		cy, _, _ := procGetSystemMetrics.Call(smCyScreen)
		mi.RcWork = rect{0, 0, int32(cx), int32(cy)}
	}
	dpi := 96
	if procGetDpiForWindow.Find() == nil && a.panelHWND != 0 {
		d, _, _ := procGetDpiForWindow.Call(uintptr(a.panelHWND))
		if d != 0 {
			dpi = int(d)
		}
	}
	w := int32(panelWidth * dpi / 96)
	h := int32(panelHeight * dpi / 96)
	margin := int32(8 * dpi / 96)
	work := mi.RcWork
	x := pt.X + int32(12*dpi/96)
	y := pt.Y + int32(12*dpi/96)
	if x+w+margin > work.Right {
		x = pt.X - w - int32(12*dpi/96)
	}
	if y+h+margin > work.Bottom {
		y = pt.Y - h - int32(12*dpi/96)
	}
	if x < work.Left+margin {
		x = work.Left + margin
	}
	if y < work.Top+margin {
		y = work.Top + margin
	}
	if x+w > work.Right-margin {
		x = work.Right - margin - w
	}
	if y+h > work.Bottom-margin {
		y = work.Bottom - margin - h
	}
	procSetWindowPos.Call(
		uintptr(a.panelHWND),
		hwndTopmost,
		uintptr(int32ToUint(x)),
		uintptr(int32ToUint(y)),
		uintptr(w),
		uintptr(h),
		swpShowWindow|swpNoActivate,
	)
	a.resizePanelBrowser()
	if !isWindows11() {
		a.applyRoundRegion()
	}
}

func int32ToUint(v int32) uintptr {
	return uintptr(uint32(v))
}

func (a *App) evalJS(js string) {
	if a.browser == nil {
		return
	}
	a.browser.Eval(js)
}

type rpcReq struct {
	ID     int               `json:"id"`
	Method string            `json:"method"`
	Params []json.RawMessage `json:"params"`
}

func (a *App) onWebMessage(msg string) {
	var req rpcReq
	if err := json.Unmarshal([]byte(msg), &req); err != nil {
		if a.log != nil {
			a.log.Error("界面 RPC 解析失败: %v（长度 %d）", err, len(msg))
		}
		return
	}
	if req.Method == "" {
		if a.log != nil {
			a.log.Error("界面 RPC 缺少方法名（长度 %d）", len(msg))
		}
		return
	}
	if req.Method == "uiLog" {
		var text string
		if len(req.Params) > 0 {
			_ = json.Unmarshal(req.Params[0], &text)
		}
		if a.log != nil && text != "" {
			if len(text) > 500 {
				text = text[:500]
			}
			a.log.Error("界面: %s", text)
		}
		b, _ := json.Marshal(map[string]any{"id": req.ID, "result": nil})
		a.evalJS(fmt.Sprintf(`window.__shuntieResolve && window.__shuntieResolve(%s)`, string(b)))
		return
	}
	res, err := a.dispatch(req.Method, req.Params)
	var payload any
	if err != nil {
		payload = map[string]any{"id": req.ID, "error": err.Error()}
	} else {
		payload = map[string]any{"id": req.ID, "result": res}
	}
	b, _ := json.Marshal(payload)
	a.evalJS(fmt.Sprintf(`window.__shuntieResolve && window.__shuntieResolve(%s)`, string(b)))
}

func (a *App) dispatch(method string, params []json.RawMessage) (any, error) {
	switch method {
	case "list":
		q := ""
		if len(params) > 0 {
			_ = json.Unmarshal(params[0], &q)
		}
		return a.listItems(q)
	case "paste":
		var id int64
		if len(params) > 0 {
			_ = json.Unmarshal(params[0], &id)
		}
		return nil, a.pasteItem(id)
	case "copy":
		var id int64
		if len(params) > 0 {
			_ = json.Unmarshal(params[0], &id)
		}
		return nil, a.copyItem(id)
	case "pin":
		var id int64
		var pinned bool
		if len(params) >= 2 {
			_ = json.Unmarshal(params[0], &id)
			_ = json.Unmarshal(params[1], &pinned)
		}
		return nil, a.hist.Pin(id, pinned)
	case "delete":
		var id int64
		if len(params) > 0 {
			_ = json.Unmarshal(params[0], &id)
		}
		return nil, a.hist.Delete(id)
	case "clear":
		return nil, a.hist.ClearUnpinned()
	case "close":
		a.hidePanel(true)
		return nil, nil
	case "settings":
		return a.settingsView(), nil
	case "saveSettings":
		if len(params) == 0 {
			return nil, fmt.Errorf("缺少设置")
		}
		return nil, a.saveSettingsJSON(params[0])
	default:
		return nil, fmt.Errorf("未知方法")
	}
}

func (a *App) listItems(q string) (any, error) {
	return a.listItemsResult(q)
}

func (a *App) listItemsResult(q string) (uiapi.ListResult, error) {
	items, err := a.hist.List(q, a.cfg.Get().HistoryLimit)
	if err != nil {
		if a.log != nil {
			a.log.Error("读取历史失败: %v", err)
		}
		return uiapi.ListResult{}, err
	}
	out := uiapi.BuildList(items, a.cfg.Get().Hotkey)
	if a.log != nil {
		a.log.Info("list 返回 %d 条", len(out.Items))
	}
	return out, nil
}

func (a *App) settingsView() map[string]any {
	s := a.cfg.Get()
	return map[string]any{
		"hotkey":         s.Hotkey,
		"historyLimit":   s.HistoryLimit,
		"autoStart":      isAutoStartEnabled(),
		"ignorePassword": s.IgnorePassword,
	}
}

func (a *App) saveSettingsJSON(raw json.RawMessage) error {
	var in struct {
		Hotkey         string `json:"hotkey"`
		HistoryLimit   int    `json:"historyLimit"`
		AutoStart      bool   `json:"autoStart"`
		IgnorePassword bool   `json:"ignorePassword"`
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return err
	}
	combo, err := hotkey.Parse(in.Hotkey)
	if err != nil {
		return err
	}
	next := config.Settings{
		Hotkey:         combo.String(),
		HistoryLimit:   in.HistoryLimit,
		AutoStart:      in.AutoStart,
		IgnorePassword: in.IgnorePassword,
	}
	prev := a.cfg.Get()
	if err := a.cfg.Update(next); err != nil {
		return err
	}
	if prev.Hotkey != next.Hotkey {
		if err := a.registerHotkey(); err != nil {
			// revert hotkey
			prev2 := a.cfg.Get()
			prev2.Hotkey = prev.Hotkey
			_ = a.cfg.Update(prev2)
			_ = a.registerHotkey()
			return fmt.Errorf("无法注册快捷键 %s，可能已被占用", next.Hotkey)
		}
	}
	if prev.HistoryLimit != a.cfg.Get().HistoryLimit {
		_ = a.hist.Trim(a.cfg.Get().HistoryLimit)
	}
	if prev.AutoStart != next.AutoStart || isAutoStartEnabled() != next.AutoStart {
		if err := setAutoStart(next.AutoStart); err != nil {
			return fmt.Errorf("无法更新开机自启：%v", err)
		}
	}
	return nil
}

func jsString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func logIf(err error) {
	if err != nil {
		log.Printf("%v", err)
	}
}

var _ = strings.TrimSpace

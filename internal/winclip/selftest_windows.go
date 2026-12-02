//go:build windows

package winclip

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	selfTestClass = "ShunTieSelfTest"

	wmClipboardUpdate = 0x031D
	wmTimer           = 0x0113
	wmDestroy         = 0x0002

	wsPopup        = 0x80000000
	wsExToolWindow = 0x00000080
	swHide         = 0

	timerPoll    = 1
	timerTimeout = 2

	pollIntervalMS = 250
	timeoutMS      = 5000
)

type selfTest struct {
	hwnd     windows.HWND
	instance windows.Handle
	seq      SeqTracker
	marker   string
	got      string
	via      string
	log      func(string, ...any)
}

var testInst *selfTest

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

type point struct{ X, Y int32 }

type msg struct {
	Hwnd    windows.HWND
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

var (
	procRegisterClassExW = modUser32.NewProc("RegisterClassExW")
	procCreateWindowExW  = modUser32.NewProc("CreateWindowExW")
	procDestroyWindow    = modUser32.NewProc("DestroyWindow")
	procShowWindow       = modUser32.NewProc("ShowWindow")
	procGetMessageW      = modUser32.NewProc("GetMessageW")
	procTranslateMessage = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW = modUser32.NewProc("DispatchMessageW")
	procDefWindowProcW   = modUser32.NewProc("DefWindowProcW")
	procSetTimer         = modUser32.NewProc("SetTimer")
	procKillTimer        = modUser32.NewProc("KillTimer")
	procPostQuitMessage  = modUser32.NewProc("PostQuitMessage")
	procGetModuleHandleW = modKernel32.NewProc("GetModuleHandleW")
)

// RunSelfTest is a standalone wrapper around Probe that also writes PASS/FAIL
// and the default selftest.log. Preferred entry is selfcheck.Run.
func RunSelfTest(stdout io.Writer) error {
	runtime.LockOSThread()
	logPath := DefaultSelfTestLogPath()
	logFile, logErr := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if stdout == nil {
		stdout = io.Discard
	}
	writers := []io.Writer{stdout}
	if logErr == nil {
		defer logFile.Close()
		writers = append(writers, logFile)
	}
	out := io.MultiWriter(writers...)
	step := 0
	say := func(format string, args ...any) {
		step++
		_, _ = fmt.Fprintf(out, "[%d] "+format+"\n", append([]any{step}, args...)...)
	}
	if logErr != nil {
		say("警告：无法写入日志文件 %s：%v（仅输出到 stdout）", logPath, logErr)
	} else {
		say("日志文件：%s", logPath)
	}
	if err := Probe(say); err != nil {
		_, _ = io.WriteString(out, "FAIL\n")
		return err
	}
	_, _ = io.WriteString(out, "PASS\n")
	return nil
}

// Probe runs the shared clipboard listen/read path and logs steps via logf.
// It does not write PASS/FAIL; the caller owns the overall result.
func Probe(logf func(string, ...any)) error {
	runtime.LockOSThread()
	if logf == nil {
		logf = func(string, ...any) {}
	}
	say := logf
	say("调用 runtime.LockOSThread，消息循环将固定在当前 OS 线程")

	st := &selfTest{log: say}
	st.marker = fmt.Sprintf("shuntie-selftest-%d-%d", time.Now().UnixNano(), os.Getpid())
	testInst = st
	defer func() { testInst = nil }()

	if err := st.createWindow(); err != nil {
		say("创建隐藏监听窗口失败：%v", err)
		return err
	}
	defer procDestroyWindow.Call(uintptr(st.hwnd))
	say("已创建隐藏监听窗口 HWND=%#x（WS_EX_TOOLWINDOW + SW_HIDE，与正式应用相同）", st.hwnd)

	if err := AddListener(st.hwnd); err != nil {
		say("AddClipboardFormatListener 失败：%v（将仅依赖序列号轮询）", err)
	} else {
		say("AddClipboardFormatListener 成功")
		defer RemoveListener(st.hwnd)
	}

	if SequenceNumberAvailable() {
		n := SequenceNumber()
		st.seq.Reset(n)
		say("GetClipboardSequenceNumber 可用，当前值 %d；启动 %dms 轮询", n, pollIntervalMS)
	} else {
		say("GetClipboardSequenceNumber 不可用，无法轮询备份")
	}
	procSetTimer.Call(uintptr(st.hwnd), timerPoll, pollIntervalMS, 0)
	procSetTimer.Call(uintptr(st.hwnd), timerTimeout, timeoutMS, 0)
	defer procKillTimer.Call(uintptr(st.hwnd), timerPoll)
	defer procKillTimer.Call(uintptr(st.hwnd), timerTimeout)

	snap, snapErr := SaveSnapshot(st.hwnd)
	if snapErr != nil {
		say("保存当前剪贴板失败：%v（测试结束后可能无法恢复）", snapErr)
	} else {
		say("已保存当前剪贴板（%s）", snapshotDesc(snap))
	}
	defer func() {
		if snapErr != nil {
			return
		}
		if err := Restore(st.hwnd, snap); err != nil {
			say("恢复原剪贴板失败：%v", err)
		} else {
			say("已恢复原剪贴板")
		}
	}()

	if err := WriteUnicodeText(st.hwnd, st.marker); err != nil {
		say("写入测试标记失败：%v", err)
		return err
	}
	say("已写入唯一测试标记（长度 %d）", len([]rune(st.marker)))

	say("等待监听或轮询抓取（最多 %d 毫秒）…", timeoutMS)
	st.loop()

	if st.got == "" {
		if c, err := Read(st.hwnd); err != nil {
			say("超时后最终读取失败：%v", err)
		} else if c.Text == st.marker {
			st.got = c.Text
			st.via = "final-read"
			say("超时后最终读取到标记（未收到 listener/poll 事件）")
		} else {
			say("超时：监听与轮询都未抓到标记（读到长度 %d，来源 %s）", len([]rune(c.Text)), c.TextSource)
		}
	}

	if st.got != st.marker {
		say("内容不一致或未抓到测试标记")
		return fmt.Errorf("自检失败：未能通过监听或轮询读回写入的剪贴板标记")
	}
	say("读回内容一致，来源：%s", st.via)
	return nil
}

func snapshotDesc(s Snapshot) string {
	var parts []string
	if s.Unicode != nil {
		parts = append(parts, "unicode")
	}
	if len(s.ANSI) > 0 {
		parts = append(parts, "ansi")
	}
	if len(s.PNG) > 0 {
		parts = append(parts, "png")
	}
	if len(s.DIB) > 0 {
		parts = append(parts, "dib")
	}
	if len(parts) == 0 {
		return "空"
	}
	out := parts[0]
	for i := 1; i < len(parts); i++ {
		out += "+" + parts[i]
	}
	return out
}

func (st *selfTest) createWindow() error {
	h, _, _ := procGetModuleHandleW.Call(0)
	st.instance = windows.Handle(h)
	className, err := windows.UTF16PtrFromString(selfTestClass)
	if err != nil {
		return err
	}
	title, err := windows.UTF16PtrFromString(selfTestClass)
	if err != nil {
		return err
	}
	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   syscall.NewCallback(selfTestWndProc),
		Instance:  st.instance,
		ClassName: className,
	}
	r, _, e := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if r == 0 && e != windows.ERROR_CLASS_ALREADY_EXISTS {
		return fmt.Errorf("RegisterClassEx: %v", e)
	}
	hwnd, _, e := procCreateWindowExW.Call(
		wsExToolWindow,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsPopup,
		0, 0, 1, 1,
		0, 0, uintptr(st.instance), 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %v", e)
	}
	st.hwnd = windows.HWND(hwnd)
	procShowWindow.Call(hwnd, swHide)
	return nil
}

func (st *selfTest) loop() {
	var m msg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func (st *selfTest) onClipboardEvent(via string) {
	if st.got != "" {
		return
	}
	c, err := Read(st.hwnd)
	if err != nil {
		st.log("通过 %s 触发后 OpenClipboard 失败：%v", via, err)
		return
	}
	if c.Text == st.marker {
		st.got = c.Text
		st.via = via
		st.log("通过 %s 抓取到标记（格式 %s）", via, c.TextSource)
		procPostQuitMessage.Call(0)
		return
	}
	if c.Text == "" && !c.HasImage {
		st.log("通过 %s 收到更新，但未能读取到文本或图片（unicode=%v ansi=%v）", via, c.HasUnicode, c.HasANSI)
	}
}

func selfTestWndProc(hwnd, message, wParam, lParam uintptr) uintptr {
	st := testInst
	if st == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, message, wParam, lParam)
		return r
	}
	switch uint32(message) {
	case wmClipboardUpdate:
		st.seq.Sync(SequenceNumber())
		st.onClipboardEvent("listener")
		return 0
	case wmTimer:
		switch wParam {
		case timerPoll:
			if st.seq.Changed(SequenceNumber()) {
				st.onClipboardEvent("poll")
			}
		case timerTimeout:
			st.log("等待超时")
			procPostQuitMessage.Call(1)
		}
		return 0
	case wmDestroy:
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, message, wParam, lParam)
	return r
}

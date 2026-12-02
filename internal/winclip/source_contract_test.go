package winclip

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func moduleRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("expected go.mod at %s: %v", root, err)
	}
	return root
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSourceLocksOSThreadAndHasClipboardBackups(t *testing.T) {
	root := moduleRoot(t)
	mainSrc := mustRead(t, filepath.Join(root, "main.go"))
	if !strings.Contains(mainSrc, "runtime.LockOSThread()") {
		t.Fatal("main() must call runtime.LockOSThread before run()")
	}

	hostSrc := mustRead(t, filepath.Join(root, "internal", "host", "host_windows.go"))
	if !strings.Contains(hostSrc, "runtime.LockOSThread()") {
		t.Fatal("host.Run must call runtime.LockOSThread before creating windows")
	}
	if !strings.Contains(hostSrc, "timerClipPoll") || !strings.Contains(hostSrc, "timerClipInitial") {
		t.Fatal("host must have sequence poll and delayed initial-capture timers")
	}

	clipSrc := mustRead(t, filepath.Join(root, "internal", "host", "clipboard_windows.go"))
	for _, needle := range []string{
		"winclip.AddListener",
		"winclip.Read",
		"无法打开剪贴板",
		"onClipboardPoll",
		"onClipboardInitial",
	} {
		if !strings.Contains(clipSrc, needle) {
			t.Fatalf("clipboard host missing %q", needle)
		}
	}

	winclipClip := mustRead(t, filepath.Join(root, "internal", "winclip", "clip_windows.go"))
	if !strings.Contains(winclipClip, "readANSIText") || !strings.Contains(winclipClip, "CFText") {
		t.Fatal("winclip must fall back to CF_TEXT")
	}

	index := mustRead(t, filepath.Join(root, "web", "index.html"))
	for _, needle := range []string{"/api/list", "无法读取历史", "retryList", "__shuntieLoadError"} {
		if !strings.Contains(index, needle) {
			t.Fatalf("index.html missing %q", needle)
		}
	}

	selfCmd := mustRead(t, filepath.Join(root, "cmd", "shuntie-selftest", "main.go"))
	if !strings.Contains(selfCmd, "runtime.LockOSThread()") {
		t.Fatal("self-test exe must lock the OS thread")
	}
	if !strings.Contains(selfCmd, "selfcheck.Run") {
		t.Fatal("self-test exe must use selfcheck.Run")
	}

	build := mustRead(t, filepath.Join(root, "build.sh"))
	if !strings.Contains(build, "ShunTieSelfTest.exe") {
		t.Fatal("build.sh must produce ShunTieSelfTest.exe")
	}
	for _, line := range strings.Split(build, "\n") {
		if strings.Contains(line, "ShunTieSelfTest.exe") && strings.Contains(line, "-H windowsgui") {
			t.Fatalf("self-test must be a console binary, got: %s", line)
		}
	}
}

func TestPanelDoesNotSwallowWMShowWindow(t *testing.T) {
	root := moduleRoot(t)
	src := mustRead(t, filepath.Join(root, "internal", "host", "panel_windows.go"))
	if !strings.Contains(src, "browser.Show()") {
		t.Fatal("show path must call browser.Show() (PutIsVisible(true))")
	}
	if !strings.Contains(src, "browser.Hide()") {
		t.Fatal("hide path must call browser.Hide()")
	}
	// The WM_SHOWWINDOW arm must not return 0; Windows needs DefWindowProc
	// to show the WebView2 child HWND.
	start := strings.Index(src, "func (a *App) handlePanel")
	if start < 0 {
		t.Fatal("missing handlePanel")
	}
	fn := src[start:]
	if i := strings.Index(fn, "\nfunc "); i > 0 {
		fn = fn[:i]
	}
	caseStart := strings.Index(fn, "case wmShowWindow:")
	if caseStart < 0 {
		t.Fatal("handlePanel must handle wmShowWindow")
	}
	rest := fn[caseStart:]
	next := strings.Index(rest[len("case wmShowWindow:"):], "\n\tcase ")
	arm := rest
	if next >= 0 {
		arm = rest[:len("case wmShowWindow:")+next]
	}
	if strings.Contains(arm, "return 0") {
		t.Fatalf("WM_SHOWWINDOW must not return 0 (would hide the WebView child):\n%s", arm)
	}
	if !strings.Contains(arm, "defWindowProc") {
		t.Fatalf("WM_SHOWWINDOW must call DefWindowProc after Resize:\n%s", arm)
	}
}

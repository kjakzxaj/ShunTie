package web_test

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func readIndex(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(file), "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestEmbeddedUIHasVisibleChromeAndEmptyState(t *testing.T) {
	html := readIndex(t)
	for _, needle := range []string{
		`id="app"`,
		`id="q"`,
		`id="list"`,
		`id="emptyState"`,
		`还没有记录`,
		`复制文本或图片后，会出现在这里`,
		`搜索记录`,
		`function boot()`,
		`window.__shuntieShow`,
		`window.__shuntieEvent`,
		`history-updated`,
		`#preview-list`,
		`/api/list`,
		`无法读取历史`,
		`retryList`,
		`listLoaded`,
		`window.__shuntieLoadError`,
		`正在读取历史`,
	} {
		if !strings.Contains(html, needle) {
			t.Errorf("missing %q", needle)
		}
	}
	// The shell must be visible without a Go handshake.
	re := regexp.MustCompile(`#app\s*\{[^}]+\}`)
	block := re.FindString(html)
	if block == "" {
		t.Fatal("missing #app CSS")
	}
	if strings.Contains(block, "opacity: 0") {
		t.Fatalf("#app default must not be hidden, got %s", block)
	}
	if !strings.Contains(block, "opacity: 1") {
		t.Fatalf("#app should be visible by default, got %s", block)
	}
	hide := regexp.MustCompile(`#app\.hiding\s*\{[^}]+\}`).FindString(html)
	if hide == "" || !strings.Contains(hide, "opacity: 0") {
		t.Fatalf("hiding state should set opacity 0, got %q", hide)
	}
}

func TestTextContrastAgainstBackground(t *testing.T) {
	html := readIndex(t)
	vars := map[string]string{}
	for _, name := range []string{"bg", "text", "muted", "card"} {
		re := regexp.MustCompile(`--` + name + `:\s*(#[0-9a-fA-F]{6})`)
		m := re.FindStringSubmatch(html)
		if len(m) != 2 {
			t.Fatalf("missing --%s", name)
		}
		vars[name] = m[1]
	}
	bg := parseHex(t, vars["bg"])
	if contrast(parseHex(t, vars["text"]), bg) < 7 {
		t.Fatalf("text contrast %.2f too low", contrast(parseHex(t, vars["text"]), bg))
	}
	if contrast(parseHex(t, vars["muted"]), bg) < 4.5 {
		t.Fatalf("muted contrast %.2f too low", contrast(parseHex(t, vars["muted"]), bg))
	}
	if contrast(parseHex(t, vars["text"]), parseHex(t, vars["card"])) < 7 {
		t.Fatalf("text on card contrast too low")
	}
}

func parseHex(t *testing.T, s string) [3]float64 {
	t.Helper()
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		t.Fatalf("bad color %s", s)
	}
	var out [3]float64
	for i := 0; i < 3; i++ {
		v, err := strconv.ParseUint(s[i*2:i*2+2], 16, 8)
		if err != nil {
			t.Fatal(err)
		}
		out[i] = lin(float64(v) / 255)
	}
	return out
}

func lin(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func lum(rgb [3]float64) float64 {
	return 0.2126*rgb[0] + 0.7152*rgb[1] + 0.0722*rgb[2]
}

func contrast(a, b [3]float64) float64 {
	l1, l2 := lum(a), lum(b)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

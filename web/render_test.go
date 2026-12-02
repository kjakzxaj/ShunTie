package web_test

import (
	"context"
	"errors"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func chromePath() string {
	if p := os.Getenv("CHROME_BIN"); p != "" {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	for _, c := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(c); err == nil {
			return p
		}
	}
	return ""
}

func TestHeadlessChromeRendersEmptyAndList(t *testing.T) {
	chrome := chromePath()
	if chrome == "" {
		t.Skip("chrome not installed")
	}
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..")
	html := filepath.Join(root, "web", "index.html")
	dist := filepath.Join(root, "dist")
	if err := os.MkdirAll(dist, 0o755); err != nil {
		t.Fatal(err)
	}
	emptyPNG := filepath.Join(dist, "panel-empty.png")
	listPNG := filepath.Join(dist, "panel-list.png")
	absHTML, _ := filepath.Abs(html)
	fileURL := "file://" + absHTML

	capture(t, chrome, fileURL, emptyPNG)
	assertVisibleUI(t, emptyPNG, "empty")

	capture(t, chrome, fileURL+"#preview-list", listPNG)
	assertVisibleUI(t, listPNG, "list")
}

func capture(t *testing.T, chrome, url, out string) {
	t.Helper()
	_ = os.Remove(out)
	profile := filepath.Join(t.TempDir(), "chrome-profile")
	args := []string{
		"--headless=new",
		"--disable-gpu",
		"--no-sandbox",
		"--user-data-dir=" + profile,
		"--no-first-run",
		"--disable-dev-shm-usage",
		"--disable-background-networking",
		"--hide-scrollbars",
		"--force-device-scale-factor=1",
		"--window-size=420,580",
		"--virtual-time-budget=8000",
		"--run-all-compositor-stages-before-draw",
		"--default-background-color=FF1B1D24",
		"--screenshot=" + out,
		url,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, chrome, args...)
	b, err := cmd.CombinedOutput()
	if err != nil {
		// Headless Chrome often writes the screenshot then keeps running.
		if st, statErr := os.Stat(out); statErr == nil && st.Size() > 1000 {
			goto waitFile
		}
		if errors.Is(err, context.DeadlineExceeded) {
			if st, statErr := os.Stat(out); statErr == nil && st.Size() > 1000 {
				goto waitFile
			}
		}
		t.Fatalf("chrome: %v\n%s", err, b)
	}
waitFile:
	// Headless chrome may need a moment to flush the file.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if st, err := os.Stat(out); err == nil && st.Size() > 1000 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("screenshot not written: %s\n%s", out, b)
}

func assertVisibleUI(t *testing.T, path, kind string) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	if b.Dx() < 300 || b.Dy() < 400 {
		t.Fatalf("%s screenshot too small: %v", kind, b)
	}
	var light, dark, distinct int
	samples := map[[3]uint8]int{}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a < 0x8000 {
				continue
			}
			lum := (r + g + bl) / 3
			if lum > 0xB000 {
				light++
			}
			if lum < 0x5000 {
				dark++
			}
			key := [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8)}
			// quantize to reduce noise
			key = [3]uint8{key[0] & 0xF0, key[1] & 0xF0, key[2] & 0xF0}
			samples[key]++
		}
	}
	for _, n := range samples {
		if n > 80 {
			distinct++
		}
	}
	opaque := light + dark
	if opaque == 0 {
		t.Fatalf("%s: no opaque pixels", kind)
	}
	// Headless Chrome on CI uses slightly dimmer anti-aliased glyphs; require a
	// modest share of bright pixels instead of a fixed count.
	minLight := max(80, (b.Dx()*b.Dy())/800)
	if light < minLight {
		t.Fatalf("%s: too few light pixels (%d, want >= %d); UI text probably missing", kind, light, minLight)
	}
	if dark < 1000 {
		t.Fatalf("%s: background missing (dark=%d)", kind, dark)
	}
	if distinct < 4 {
		t.Fatalf("%s: almost flat image (%d color buckets), looks blank", kind, distinct)
	}
}

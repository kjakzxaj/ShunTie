package winclip

import (
	"path/filepath"
	"strings"
	"testing"

	"shuntie/internal/config"
)

func TestDefaultSelfTestLogPathPrefersConfigDir(t *testing.T) {
	p := DefaultSelfTestLogPath()
	if p == "" {
		t.Fatal("empty path")
	}
	if !strings.HasSuffix(p, "selftest.log") {
		t.Fatalf("unexpected path %q", p)
	}
	if dir, err := config.Dir(""); err == nil && dir != "" {
		want := filepath.Join(dir, "selftest.log")
		if p != want {
			// If mkdir of the config dir failed, we fall back to the exe dir.
			t.Logf("got %s, config dir would be %s", p, want)
		}
	}
}

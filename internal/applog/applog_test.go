package applog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoggerWritesAndRotates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "shuntie.log")
	lg, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	lg.Info("hello %s", "world")
	lg.Error("boom")
	if err := lg.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "[INFO] hello world") || !strings.Contains(s, "[ERROR] boom") {
		t.Fatalf("log body: %q", s)
	}

	if err := os.WriteFile(path, make([]byte, maxBytes+8), 0o600); err != nil {
		t.Fatal(err)
	}
	lg, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	lg.Info("after")
	_ = lg.Close()
	if _, err := os.Stat(path + ".old"); err != nil {
		t.Fatal("expected rotated .old")
	}
	b, _ = os.ReadFile(path)
	if !strings.Contains(string(b), "[INFO] after") {
		t.Fatalf("new log: %q", b)
	}
}

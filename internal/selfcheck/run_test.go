package selfcheck

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFixtureStoreListCounts(t *testing.T) {
	src := CommittedFixturePath()
	if src == "" {
		t.Fatal("missing committed testdata/history.db fixture")
	}
	dir := t.TempDir()
	if err := VerifyFixtureList(src, dir); err != nil {
		t.Fatal(err)
	}
	// Opening the copy must not modify the original file's size or mtime.
	orig, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	copyPath := filepath.Join(dir, "history.db")
	// VerifyFixtureList already copied once; compare against a second independent copy's counts only.
	total, texts, images, err := ListCounts(copyPath)
	if err != nil {
		t.Fatal(err)
	}
	if total != FixtureTotal || texts != FixtureText || images != FixtureImages {
		t.Fatalf("counts %d/%d/%d", total, texts, images)
	}
	after, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() != orig.Size() {
		t.Fatal("original history.db size changed")
	}
}

func TestRunHTTPEndToEnd(t *testing.T) {
	var buf bytes.Buffer
	err := Run(&buf, Options{
		LogPath:  filepath.Join(t.TempDir(), "selftest.log"),
		TempDir:  t.TempDir(),
		SkipClip: true,
	})
	if err != nil {
		t.Fatalf("Run failed: %v\n%s", err, buf.String())
	}
	out := buf.String()
	if !strings.Contains(out, "PASS") {
		t.Fatalf("expected PASS, got:\n%s", out)
	}
	if !strings.Contains(out, "临时库 GET /api/list 返回 5 条") {
		t.Fatalf("expected temp store HTTP check, got:\n%s", out)
	}
}

func TestRunWithCommittedFixture(t *testing.T) {
	src := CommittedFixturePath()
	if src == "" {
		t.Fatal("missing committed testdata/history.db fixture")
	}
	var buf bytes.Buffer
	err := Run(&buf, Options{
		LogPath:   filepath.Join(t.TempDir(), "selftest.log"),
		TempDir:   t.TempDir(),
		HistoryDB: src,
		SkipClip:  true,
	})
	if err != nil {
		t.Fatalf("Run failed: %v\n%s", err, buf.String())
	}
	out := buf.String()
	if !strings.Contains(out, "PASS") {
		t.Fatalf("expected PASS, got:\n%s", out)
	}
	if !strings.Contains(out, "store.List 读出 31 条") {
		t.Fatalf("expected fixture list confirmation, got:\n%s", out)
	}
	if !strings.Contains(out, "GET /api/list 返回 31 条") {
		t.Fatalf("expected API fixture confirmation, got:\n%s", out)
	}
	// Guard against accidentally dumping clipboard bodies into the report.
	if strings.Contains(out, "preview") && strings.Contains(out, "text:") {
		t.Fatal("self-test output looks like it included item bodies")
	}
}

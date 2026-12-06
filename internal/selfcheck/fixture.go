package selfcheck

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"shuntie/internal/cliputil"
	"shuntie/internal/store"
)

// Synthetic regression fixture checked into testdata/ (see scripts/gen_selfcheck_fixture.go).
// Tests must only assert counts, never log or print item text or previews.
const (
	FixtureTotal  = 31
	FixtureText   = 24
	FixtureImages = 7
)

// CommittedFixturePath returns the in-repo synthetic history.db used on CI.
func CommittedFixturePath() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	p := filepath.Join(filepath.Dir(file), "testdata", "history.db")
	if st, err := os.Stat(p); err == nil && !st.IsDir() {
		return p
	}
	return ""
}

// FindFixture returns a readable history.db path if one is available.
func FindFixture() string {
	if p := os.Getenv("SHUNTIE_SELFTEST_HISTORY"); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	if p := CommittedFixturePath(); p != "" {
		return p
	}
	return ""
}

// CopyDB copies a SQLite database (and WAL/SHM sidecars if present) into destDir.
func CopyDB(src, destDir string) (string, error) {
	if err := os.MkdirAll(destDir, 0o700); err != nil {
		return "", err
	}
	dst := filepath.Join(destDir, "history.db")
	if err := copyFile(src, dst); err != nil {
		return "", err
	}
	for _, suf := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(src + suf); err == nil {
			if err := copyFile(src+suf, dst+suf); err != nil {
				return "", err
			}
		}
	}
	return dst, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

// ListCounts opens path with store.Open and returns total/text/image counts.
// It never inspects or returns item bodies.
func ListCounts(path string) (total, texts, images int, err error) {
	s, err := store.Open(path)
	if err != nil {
		return 0, 0, 0, err
	}
	defer s.Close()
	items, err := s.List("", 2000)
	if err != nil {
		return 0, 0, 0, err
	}
	for _, it := range items {
		switch it.Kind {
		case cliputil.KindText:
			texts++
		case cliputil.KindImage:
			images++
		}
	}
	return len(items), texts, images, nil
}

// VerifyFixtureList copies src to destDir and asserts the known fixture counts.
func VerifyFixtureList(src, destDir string) error {
	dst, err := CopyDB(src, destDir)
	if err != nil {
		return err
	}
	total, texts, images, err := ListCounts(dst)
	if err != nil {
		return err
	}
	if total != FixtureTotal || texts != FixtureText || images != FixtureImages {
		return fmt.Errorf("store.List 条数不符：共 %d 条（文本 %d，图片 %d），期望 %d（文本 %d，图片 %d）",
			total, texts, images, FixtureTotal, FixtureText, FixtureImages)
	}
	return nil
}

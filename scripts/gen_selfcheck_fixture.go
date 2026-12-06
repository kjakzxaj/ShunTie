//go:build ignore

// gen_selfcheck_fixture builds internal/selfcheck/testdata/history.db for portable
// CI. Contents are synthetic markers only, never real clipboard data.
package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"

	"shuntie/internal/cliputil"
	"shuntie/internal/selfcheck"
	"shuntie/internal/store"
)

func main() {
	root, err := moduleRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out := filepath.Join(root, "internal", "selfcheck", "testdata", "history.db")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	_ = os.Remove(out)
	s, err := store.Open(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer s.Close()
	for i := 0; i < selfcheck.FixtureText; i++ {
		if _, err := s.AddText(fmt.Sprintf("shuntie-fixture-text-%02d", i), 2000); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	for i := 0; i < selfcheck.FixtureImages; i++ {
		src := image.NewRGBA(image.Rect(0, 0, 12, 12))
		src.Set(0, 0, color.RGBA{uint8(20 + i*8), 40, 60, 255})
		png, err := cliputil.EncodePNG(src)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		thumb, err := cliputil.MakeThumbPNG(src, 12)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if _, err := s.AddImage(png, 12, 12, thumb, 2000); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	total, texts, images, err := selfcheck.ListCounts(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if total != selfcheck.FixtureTotal || texts != selfcheck.FixtureText || images != selfcheck.FixtureImages {
		fmt.Fprintf(os.Stderr, "counts %d/%d/%d want %d/%d/%d\n", total, texts, images, selfcheck.FixtureTotal, selfcheck.FixtureText, selfcheck.FixtureImages)
		os.Exit(1)
	}
	fmt.Println("wrote", out)
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found")
		}
		dir = parent
	}
}
package store

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"

	"shuntie/internal/cliputil"
)

func openTest(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestAddTextListSearchDedup(t *testing.T) {
	s := openTest(t)
	a, err := s.AddText("Hello 世界", 20)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == 0 || a.Preview != "Hello 世界" {
		t.Fatalf("%+v", a)
	}
	// duplicate moves to top, same id
	b, err := s.AddText("Hello 世界", 20)
	if err != nil {
		t.Fatal(err)
	}
	if b.ID != a.ID {
		t.Fatalf("dedup id %d vs %d", b.ID, a.ID)
	}
	if b.UpdatedAt < a.UpdatedAt {
		t.Fatal("updated_at should bump")
	}
	_, err = s.AddText("另一条记录", 20)
	if err != nil {
		t.Fatal(err)
	}
	items, err := s.List("", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("len=%d", len(items))
	}
	found, err := s.List("世界", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].ID != a.ID {
		t.Fatalf("%+v", found)
	}
	none, err := s.List("不存在的关键词xyz", 50)
	if err != nil || len(none) != 0 {
		t.Fatalf("search miss: %v %d", err, len(none))
	}
}

func TestLikeWildcardDoesNotMatchEverything(t *testing.T) {
	s := openTest(t)
	if _, err := s.AddText("100% sure", 20); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddText("under_score", 20); err != nil {
		t.Fatal(err)
	}
	got, err := s.List("%", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Preview != "100% sure" {
		t.Fatalf("%% should be literal, got %+v", got)
	}
	got, err = s.List("_", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Preview != "under_score" {
		t.Fatalf("_ should be literal, got %+v", got)
	}
}

func TestPinDeleteClearAndTrim(t *testing.T) {
	s := openTest(t)
	var ids []int64
	for i := 0; i < 6; i++ {
		it, err := s.AddText(string(rune('A'+i))+" item", 100)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, it.ID)
	}
	if err := s.Pin(ids[0], true); err != nil {
		t.Fatal(err)
	}
	if err := s.Trim(3); err != nil {
		t.Fatal(err)
	}
	n, err := s.Count()
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("count after trim=%d", n)
	}
	pinned, err := s.Get(ids[0])
	if err != nil || !pinned.Pinned {
		t.Fatal("pinned item must survive trim")
	}
	items, err := s.List("", 20)
	if err != nil {
		t.Fatal(err)
	}
	if !items[0].Pinned {
		t.Fatal("pinned should sort first")
	}
	if err := s.ClearUnpinned(); err != nil {
		t.Fatal(err)
	}
	n, _ = s.Count()
	if n != 1 {
		t.Fatalf("after clear unpinned count=%d", n)
	}
	if err := s.Delete(ids[0]); err != nil {
		t.Fatal(err)
	}
	n, _ = s.Count()
	if n != 0 {
		t.Fatalf("after delete count=%d", n)
	}
}

func TestTrimKeepsExcessPins(t *testing.T) {
	s := openTest(t)
	for i := 0; i < 4; i++ {
		it, err := s.AddText("pin "+string(rune('1'+i)), 100)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Pin(it.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.AddText("ephemeral", 100); err != nil {
		t.Fatal(err)
	}
	if err := s.Trim(2); err != nil {
		t.Fatal(err)
	}
	n, _ := s.Count()
	if n != 4 {
		t.Fatalf("all pins should remain, got %d", n)
	}
}

func TestRejectEmptyText(t *testing.T) {
	s := openTest(t)
	if _, err := s.AddText("   \n\t", 10); err == nil {
		t.Fatal("expected error")
	}
}

func TestAddImageAndGet(t *testing.T) {
	s := openTest(t)
	src := image.NewRGBA(image.Rect(0, 0, 32, 24))
	src.Set(0, 0, color.RGBA{200, 10, 10, 255})
	png, err := cliputil.EncodePNG(src)
	if err != nil {
		t.Fatal(err)
	}
	thumb, err := cliputil.MakeThumbPNG(src, 16)
	if err != nil {
		t.Fatal(err)
	}
	it, err := s.AddImage(png, 32, 24, thumb, 10)
	if err != nil {
		t.Fatal(err)
	}
	if it.Kind != cliputil.KindImage || it.Preview != "图片 · 32×24" {
		t.Fatalf("%+v", it)
	}
	got, err := s.Get(it.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Image) != len(png) || len(got.Thumb) == 0 {
		t.Fatalf("image %d thumb %d", len(got.Image), len(got.Thumb))
	}
	items, err := s.List("", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || len(items[0].Image) != 0 || len(items[0].Thumb) == 0 {
		t.Fatal("list should include thumb but not full image")
	}
}

func TestAddTextRespectsLimitImmediately(t *testing.T) {
	s := openTest(t)
	for i := 0; i < 5; i++ {
		if _, err := s.AddText("row-"+string(rune('a'+i)), 3); err != nil {
			t.Fatal(err)
		}
	}
	n, _ := s.Count()
	if n != 3 {
		t.Fatalf("count=%d", n)
	}
}

func TestEmptyListThenNewestCopyOnTop(t *testing.T) {
	s := openTest(t)
	items, err := s.List("", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("empty store should list nothing, got %d", len(items))
	}
	first, err := s.AddText("先复制的内容", 1000)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.AddText("后复制的内容", 1000)
	if err != nil {
		t.Fatal(err)
	}
	items, err = s.List("", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ID != second.ID || items[1].ID != first.ID {
		t.Fatalf("newest should be first: %+v", items)
	}
	if items[0].Preview != "后复制的内容" {
		t.Fatalf("preview %q", items[0].Preview)
	}
}

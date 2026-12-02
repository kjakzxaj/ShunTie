package cliputil

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func TestPreviewTextCollapseAndTruncate(t *testing.T) {
	got := PreviewText("  hello\n\tworld  ", 80)
	if got != "hello world" {
		t.Fatalf("got %q", got)
	}
	long := strings.Repeat("字", 200)
	got = PreviewText(long, 10)
	if RuneCount(got) != 10 || !strings.HasSuffix(got, "…") {
		t.Fatalf("got %q runes=%d", got, RuneCount(got))
	}
	if PreviewText("   \n", 10) != "" {
		t.Fatal("expected empty preview")
	}
}

func TestHashStableAndKindScoped(t *testing.T) {
	a := HashText("hello")
	b := HashText("hello")
	if a != b || len(a) != 64 {
		t.Fatalf("hash %q", a)
	}
	if HashText("hello") == HashBytes(KindImage, []byte("hello")) {
		t.Fatal("text and image hashes should differ")
	}
}

func TestThumbnailAndPNG(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 400, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 400; x++ {
			src.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 80, A: 255})
		}
	}
	thumb := Thumbnail(src, 80)
	if thumb.Bounds().Dx() != 80 || thumb.Bounds().Dy() != 40 {
		t.Fatalf("thumb size %v", thumb.Bounds())
	}
	pngb, err := MakeThumbPNG(src, 80)
	if err != nil {
		t.Fatal(err)
	}
	img, err := DecodeImage(pngb)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 80 || img.Bounds().Dy() != 40 {
		t.Fatalf("decoded size %v", img.Bounds())
	}
	small := image.NewRGBA(image.Rect(0, 0, 10, 10))
	got := Thumbnail(small, 80)
	if got.Bounds().Dx() != 10 || got.Bounds().Dy() != 10 {
		t.Fatalf("should not upscale, got %v", got.Bounds())
	}
}

func TestDIBRoundTrip(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	src.SetNRGBA(0, 0, color.NRGBA{255, 0, 0, 255})
	src.SetNRGBA(1, 0, color.NRGBA{0, 255, 0, 255})
	src.SetNRGBA(2, 0, color.NRGBA{0, 0, 255, 255})
	src.SetNRGBA(0, 1, color.NRGBA{255, 255, 0, 255})
	src.SetNRGBA(1, 1, color.NRGBA{255, 0, 255, 255})
	src.SetNRGBA(2, 1, color.NRGBA{0, 255, 255, 255})

	dib, err := EncodeDIB(src)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeDIB(dib)
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			gr, gg, gb, ga := got.At(x, y).RGBA()
			sr, sg, sb, sa := src.At(x, y).RGBA()
			if abs32(gr, sr) > 256 || abs32(gg, sg) > 256 || abs32(gb, sb) > 256 || abs32(ga, sa) > 256 {
				t.Fatalf("pixel %d,%d got %d %d %d %d want %d %d %d %d", x, y, gr, gg, gb, ga, sr, sg, sb, sa)
			}
		}
	}
}

func TestDecode24BitDIB(t *testing.T) {
	// 2x1 bottom-up 24-bpp, rows padded to 4 bytes: 6 pixel bytes + 2 pad.
	dib := make([]byte, 40+8)
	dib[0] = 40
	dib[4] = 2 // width
	dib[8] = 1 // height
	dib[12] = 1
	dib[14] = 24
	// pixels BGR: red, green
	dib[40] = 0
	dib[41] = 0
	dib[42] = 255
	dib[43] = 0
	dib[44] = 255
	dib[45] = 0
	img, err := DecodeDIB(dib)
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ := img.At(0, 0).RGBA()
	if r>>8 != 255 || g>>8 != 0 || b>>8 != 0 {
		t.Fatalf("first pixel %d %d %d", r>>8, g>>8, b>>8)
	}
	r, g, b, _ = img.At(1, 0).RGBA()
	if r>>8 != 0 || g>>8 != 255 || b>>8 != 0 {
		t.Fatalf("second pixel %d %d %d", r>>8, g>>8, b>>8)
	}
}

func TestLikeEscape(t *testing.T) {
	if LikeEscape(`a%b_c\d`) != `a\%b\_c\\d` {
		t.Fatalf("got %q", LikeEscape(`a%b_c\d`))
	}
}

func TestPNGRoundTripViaDecode(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 4))
	src.Set(0, 0, color.RGBA{10, 20, 30, 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	img, err := DecodeImage(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ := img.At(0, 0).RGBA()
	if uint8(r>>8) != 10 || uint8(g>>8) != 20 || uint8(b>>8) != 30 {
		t.Fatalf("got %d %d %d", r>>8, g>>8, b>>8)
	}
}

func abs32(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}
